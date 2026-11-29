package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type cancelAttempt struct {
	caller accounts.Caller
	id     BookingID
	now    time.Time
}

func (s *Service) Cancel(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error) {
	attempt := cancelAttempt{caller: caller, id: id, now: s.clock()}
	var cancelled Booking
	err := s.store.Atomically(ctx, func(tx Tx) error {
		var cancelErr error
		cancelled, cancelErr = s.cancelInTransaction(ctx, tx, attempt)
		return cancelErr
	})
	return cancelled, err
}

func (s *Service) cancelInTransaction(ctx context.Context, tx Tx, attempt cancelAttempt) (Booking, error) {
	existing, err := tx.FindBooking(ctx, attempt.id)
	if err != nil {
		return Booking{}, err
	}
	if existing.UserID != attempt.caller.ID {
		return Booking{}, ErrBookingNotFound
	}
	next, err := nextBookingStatus(existing.Status, eventCancel)
	if err != nil {
		return Booking{}, err
	}
	if !existing.Slot.Start().After(attempt.now) {
		return Booking{}, ErrBookingStarted
	}
	written, err := tx.WriteStatus(ctx, StatusChange{ID: attempt.id, Status: next, At: attempt.now})
	if err != nil {
		return Booking{}, err
	}
	if err := releaseSeat(ctx, tx, existing.RoomID, existing.Slot, attempt.now); err != nil {
		return Booking{}, err
	}
	return written, nil
}
