package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type bookingAttempt struct {
	caller accounts.Caller
	roomID RoomID
	slot   Slot
	now    time.Time
}

func (s *Service) Book(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (Booking, error) {
	slot, err := NewSlot(start, s.location)
	if err != nil {
		return Booking{}, err
	}
	attempt := bookingAttempt{caller: caller, roomID: roomID, slot: slot, now: s.clock()}
	var booked Booking
	err = s.store.Atomically(ctx, func(tx Tx) error {
		var bookErr error
		booked, bookErr = s.bookInTransaction(ctx, tx, attempt)
		return bookErr
	})
	return booked, err
}

func (s *Service) bookInTransaction(ctx context.Context, tx Tx, attempt bookingAttempt) (Booking, error) {
	room, err := tx.FindLiveRoom(ctx, attempt.roomID)
	if err != nil {
		return Booking{}, err
	}
	if err := checkBookable(attempt.slot, room.Hours, attempt.now, s.location); err != nil {
		return Booking{}, err
	}
	held, err := tx.HoldsConfirmedAt(ctx, attempt.caller.ID, attempt.slot)
	if err != nil {
		return Booking{}, err
	}
	if held {
		return Booking{}, ErrAlreadyBookedThisHour
	}
	taken, err := tx.CountConfirmed(ctx, attempt.roomID, attempt.slot)
	if err != nil {
		return Booking{}, err
	}
	if taken >= room.Capacity {
		return Booking{}, ErrSlotFull
	}
	return tx.InsertBooking(ctx, NewBooking{RoomID: attempt.roomID, UserID: attempt.caller.ID, Slot: attempt.slot, CreatedAt: attempt.now})
}
