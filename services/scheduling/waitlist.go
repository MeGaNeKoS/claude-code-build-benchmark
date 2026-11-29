package scheduling

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type WaitlistEntryID int64

type WaitlistStatus string

const (
	WaitlistWaiting  WaitlistStatus = "waiting"
	WaitlistPromoted WaitlistStatus = "promoted"
	WaitlistSkipped  WaitlistStatus = "skipped"
	WaitlistExpired  WaitlistStatus = "expired"
)

type WaitlistEntry struct {
	ID        WaitlistEntryID
	RoomID    RoomID
	RoomName  RoomName
	AccountID accounts.AccountID
	Slot      SlotStart
	Status    WaitlistStatus
	CreatedAt time.Time
}

type NewWaitlistEntry struct {
	RoomID    RoomID
	AccountID accounts.AccountID
	Slot      SlotStart
	CreatedAt time.Time
}

func (s *Service) JoinWaitlist(ctx context.Context, caller accounts.Caller, input BookingInput) (WaitlistEntry, error) {
	now := s.now()
	slot, err := parseSlotStart(input.SlotStart, s.location)
	if err != nil {
		return WaitlistEntry{}, err
	}
	if err = checkSlotTiming(slot, now, s.location); err != nil {
		return WaitlistEntry{}, err
	}
	var entry WaitlistEntry
	err = s.store.InWriteTx(ctx, func(tx WriteTx) error {
		var joinErr error
		entry, joinErr = s.joinInTx(ctx, tx, caller.AccountID, input.RoomID, slot, now)
		return joinErr
	})
	return entry, err
}

func (s *Service) joinInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, roomID RoomID, slot SlotStart, now time.Time) (WaitlistEntry, error) {
	room, err := tx.FindRoom(ctx, roomID)
	if err != nil {
		return WaitlistEntry{}, err
	}
	if err = checkOpeningHours(room, slot, s.location); err != nil {
		return WaitlistEntry{}, err
	}
	if err = s.checkAccountFreeAt(ctx, tx, account, slot); err != nil {
		return WaitlistEntry{}, err
	}
	if err = checkNotWaiting(ctx, tx, account, room.ID, slot); err != nil {
		return WaitlistEntry{}, err
	}
	if err = checkSlotIsFull(ctx, tx, room, slot); err != nil {
		return WaitlistEntry{}, err
	}
	entry, err := tx.InsertWaitlistEntry(ctx, NewWaitlistEntry{RoomID: room.ID, AccountID: account, Slot: slot, CreatedAt: now})
	if err != nil {
		return WaitlistEntry{}, err
	}
	entry.RoomName = room.Name
	return entry, nil
}

func checkNotWaiting(ctx context.Context, tx WriteTx, account accounts.AccountID, room RoomID, slot SlotStart) error {
	waiting, err := tx.IsWaiting(ctx, account, room, slot)
	if err != nil {
		return err
	}
	if waiting {
		return ErrAlreadyWaiting
	}
	return nil
}

func checkSlotIsFull(ctx context.Context, tx WriteTx, room Room, slot SlotStart) error {
	confirmed, err := tx.CountConfirmed(ctx, room.ID, slot)
	if err != nil {
		return err
	}
	if hasFreeSeat(confirmed, room.Capacity) {
		return ErrSeatsAvailable
	}
	return nil
}

func (s *Service) MyWaitlist(ctx context.Context, caller accounts.Caller) ([]WaitlistEntry, error) {
	return s.store.WaitingEntriesOfAccountStartingAfter(ctx, caller.AccountID, s.now())
}
