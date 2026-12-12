package booking

import (
	"context"
	"time"
)

type Entry struct {
	Request
	ID int64
}

type Queue interface {
	Enqueue(Request) (int64, error)
	Expire(time.Time) error
	Remove(Ownership, time.Time) error
	QueuedStarts(int64) ([]time.Time, error)
	DropQueue(Slot) error
	Pop(Slot) (int64, error)
}

var ErrDuplicateWait = conflict("duplicate_wait", "You are already waiting for this room and hour.")

func (s *Service) Prune(ctx context.Context) error {
	return s.store.Change(ctx, func(tx Writer) error { return tx.Expire(s.now()) })
}

func (s *Service) Join(ctx context.Context, request Request) (Entry, error) {
	entry := Entry{Request: request}
	err := s.store.Change(ctx, func(tx Writer) error {
		room, err := s.checkRequest(tx, request, 0)
		if err != nil {
			return err
		}
		taken, err := tx.Taken(request.Slot)
		if err != nil {
			return err
		}
		if taken < room.Capacity {
			return conflict("seats_available", "There are free seats. Book directly.")
		}
		if err := tx.Expire(s.now()); err != nil {
			return err
		}
		if err := checkWindow(request.Start, s.now()); err != nil {
			return err
		}
		entry.ID, err = tx.Enqueue(request)
		return err
	})
	return entry, err
}

func (s *Service) Waits(ctx context.Context, page Page) (entries []Entry, err error) {
	err = s.store.View(ctx, func(tx Reader) error {
		entries, err = tx.Waits(page, s.now())
		if err != nil {
			return err
		}
		for i := range entries {
			entries[i].Start = entries[i].Start.In(s.zone)
		}
		return nil
	})
	return
}

func (s *Service) Withdraw(ctx context.Context, key Ownership) error {
	return s.store.Change(ctx, func(tx Writer) error {
		if err := tx.Expire(s.now()); err != nil {
			return err
		}
		return tx.Remove(key, s.now())
	})
}
