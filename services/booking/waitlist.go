package booking

import (
	"context"
	"errors"
	"time"

	"roombooking/services/accounts"
)

var (
	ErrSlotHasFreeSeats  = errors.New("the slot still has a free seat")
	ErrAlreadyWaitlisted = errors.New("the person already waits for this room and slot")
)

type WaitlistEntry struct {
	RoomID   RoomID
	UserID   accounts.UserID
	Slot     Slot
	JoinedAt time.Time
}

type OwnWaitlistEntry struct {
	Entry    WaitlistEntry
	RoomName string
}

type waitlistAttempt struct {
	caller accounts.Caller
	roomID RoomID
	slot   Slot
	now    time.Time
}

func (s *Service) JoinWaitlist(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (WaitlistEntry, error) {
	slot, err := NewSlot(start, s.location)
	if err != nil {
		return WaitlistEntry{}, err
	}
	attempt := waitlistAttempt{caller: caller, roomID: roomID, slot: slot, now: s.clock()}
	var joined WaitlistEntry
	err = s.store.Atomically(ctx, func(tx Tx) error {
		var joinErr error
		joined, joinErr = s.joinInTransaction(ctx, tx, attempt)
		return joinErr
	})
	return joined, err
}

func (s *Service) joinInTransaction(ctx context.Context, tx Tx, attempt waitlistAttempt) (WaitlistEntry, error) {
	room, err := tx.FindLiveRoom(ctx, attempt.roomID)
	if err != nil {
		return WaitlistEntry{}, err
	}
	if err := checkBookable(attempt.slot, room.Hours, attempt.now, s.location); err != nil {
		return WaitlistEntry{}, err
	}
	held, err := tx.HoldsConfirmedAtExcept(ctx, ConfirmedHold{User: attempt.caller.ID, Slot: attempt.slot, Except: noBooking})
	if err != nil {
		return WaitlistEntry{}, err
	}
	if held {
		return WaitlistEntry{}, ErrAlreadyBookedThisHour
	}
	taken, err := tx.CountConfirmed(ctx, room.ID, attempt.slot)
	if err != nil {
		return WaitlistEntry{}, err
	}
	if taken < room.Capacity {
		return WaitlistEntry{}, ErrSlotHasFreeSeats
	}
	entry := WaitlistEntry{RoomID: attempt.roomID, UserID: attempt.caller.ID, Slot: attempt.slot, JoinedAt: attempt.now}
	if err := tx.InsertWaitlistEntry(ctx, entry); err != nil {
		return WaitlistEntry{}, err
	}
	return entry, nil
}

func (s *Service) OwnWaitlist(ctx context.Context, caller accounts.Caller) ([]OwnWaitlistEntry, error) {
	return s.store.ListOwnWaitlistStartingAfter(ctx, caller.ID, s.clock())
}
