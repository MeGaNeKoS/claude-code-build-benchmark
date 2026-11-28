package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type JoinView struct {
	Slot           SlotView
	AlreadyWaiting bool
}

type EntryJoin struct {
	Entry  WaitingEntry
	Decide func(view JoinView) error
}

type EntryWithdraw struct {
	ID     EntryID
	Decide func(current WaitingEntry) (WaitingEntry, error)
}

func (s *Service) JoinWaitlist(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (WaitingEntry, error) {
	now := s.now()
	entry := s.newEntry(caller.ID, roomID, start, now)
	decide := func(view JoinView) error {
		return checkJoin(view, start, now, s.location)
	}
	if err := s.store.JoinWaitlist(ctx, EntryJoin{Entry: entry, Decide: decide}); err != nil {
		return WaitingEntry{}, err
	}
	return entry, nil
}

func (s *Service) newEntry(account accounts.AccountID, room RoomID, start, now time.Time) WaitingEntry {
	return WaitingEntry{
		ID:       EntryID(s.newID()),
		Account:  account,
		RoomID:   room,
		Start:    start,
		State:    EntryWaiting,
		JoinedAt: now,
	}
}

func checkJoin(view JoinView, start, now time.Time, location *time.Location) error {
	if err := checkSlotTime(view.Slot.Room, start, now, location); err != nil {
		return err
	}
	if view.Slot.Confirmed < view.Slot.Room.Capacity {
		return ErrSlotHasFreeSeats
	}
	if view.Slot.HolderHasHour {
		return ErrAlreadyBookedThisHour
	}
	if view.AlreadyWaiting {
		return ErrAlreadyWaiting
	}
	return nil
}

func (s *Service) WithdrawEntry(ctx context.Context, caller accounts.Caller, id EntryID) (WaitingEntry, error) {
	now := s.now()
	withdraw := EntryWithdraw{
		ID: id,
		Decide: func(current WaitingEntry) (WaitingEntry, error) {
			return withdrawnEntry(current, caller.ID, now)
		},
	}
	return s.store.WithdrawEntry(ctx, withdraw)
}

func withdrawnEntry(current WaitingEntry, caller accounts.AccountID, now time.Time) (WaitingEntry, error) {
	if current.Account != caller {
		return WaitingEntry{}, ErrEntryNotFound
	}
	return endEntry(current, EntryWithdrawn, now)
}

func (s *Service) MyWaitlistEntries(ctx context.Context, caller accounts.Caller, from, to *LocalDate) ([]EntryListing, error) {
	first, last, err := bookingRange(localDateOf(s.now(), s.location), from, to)
	if err != nil {
		return nil, err
	}
	return s.store.EntriesOf(ctx, caller.ID, first.startIn(s.location), last.addDays(1).startIn(s.location))
}
