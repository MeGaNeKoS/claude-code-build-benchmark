package booking

import (
	"context"
	"fmt"
	"time"
)

type Status string

const (
	Confirmed Status = "confirmed"
	Cancelled Status = "cancelled"
)

type Request struct {
	Slot
	OwnerID int64
}

type Ownership struct{ ID, OwnerID int64 }

type Reservation struct {
	Request
	ID          int64
	Status      Status
	Created     time.Time
	CancelledAt *time.Time
}

type Page struct {
	OwnerID, After int64
	Limit          int
}

func (s *Service) Reserve(ctx context.Context, request Request) (reservation Reservation, err error) {
	err = s.store.Change(ctx, func(tx Writer) error {
		if err := s.checkDestination(tx, request, 0); err != nil {
			return err
		}
		reservation, err = s.confirm(tx, request)
		return err
	})
	return
}

func (s *Service) checkDestination(tx Reader, request Request, source int64) error {
	room, err := s.checkRequest(tx, request, source)
	if err != nil {
		return err
	}
	taken, err := tx.Taken(request.Slot)
	if err != nil {
		return err
	}
	if taken >= room.Capacity {
		return conflict("room_full", fmt.Sprintf("No seats remain (capacity %d).", room.Capacity))
	}
	return nil
}

func (s *Service) checkRequest(tx Reader, request Request, source int64) (Room, error) {
	if err := checkWindow(request.Start, s.now()); err != nil {
		return Room{}, err
	}
	room, err := tx.Room(request.RoomID)
	if err != nil {
		return Room{}, err
	}
	if !room.open(request.Start) {
		return Room{}, conflict("room_closed", "This room is closed at the requested hour.")
	}
	holds, err := tx.Holds(request, source)
	if err != nil {
		return Room{}, err
	}
	if holds {
		return Room{}, conflict("personal_conflict", "You already hold a booking for this hour.")
	}
	return room, nil
}

func (s *Service) confirm(tx Writer, request Request) (Reservation, error) {
	now := s.now()
	if err := checkWindow(request.Start, now); err != nil {
		return Reservation{}, err
	}
	item := Reservation{Request: request, Status: Confirmed, Created: now.In(s.zone)}
	id, err := tx.Insert(item)
	item.ID = id
	return item, err
}

func (s *Service) Personal(ctx context.Context, page Page) (items []Reservation, err error) {
	err = s.store.View(ctx, func(r Reader) error {
		items, err = r.Personal(page)
		if err != nil {
			return err
		}
		for i := range items {
			items[i].localize(s.zone)
		}
		return nil
	})
	return
}

func (s *Service) Booking(ctx context.Context, key Ownership) (item Reservation, err error) {
	err = s.store.View(ctx, func(r Reader) error {
		item, err = r.Owned(key)
		return err
	})
	item.localize(s.zone)
	return
}

func (item *Reservation) localize(zone *time.Location) {
	item.Start = item.Start.In(zone)
	item.Created = item.Created.In(zone)
	if item.CancelledAt != nil {
		cancelled := item.CancelledAt.In(zone)
		item.CancelledAt = &cancelled
	}
}
