package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type RescheduleRequest struct {
	ID     BookingID
	RoomID RoomID
	Start  time.Time
}

type rescheduleAttempt struct {
	caller accounts.Caller
	id     BookingID
	roomID RoomID
	slot   Slot
	now    time.Time
}

func (s *Service) Reschedule(ctx context.Context, caller accounts.Caller, request RescheduleRequest) (Booking, error) {
	slot, err := NewSlot(request.Start, s.location)
	if err != nil {
		return Booking{}, err
	}
	attempt := rescheduleAttempt{caller: caller, id: request.ID, roomID: request.RoomID, slot: slot, now: s.clock()}
	var moved Booking
	err = s.store.Atomically(ctx, func(tx Tx) error {
		var moveErr error
		moved, moveErr = s.rescheduleInTransaction(ctx, tx, attempt)
		return moveErr
	})
	return moved, err
}

func (s *Service) rescheduleInTransaction(ctx context.Context, tx Tx, attempt rescheduleAttempt) (Booking, error) {
	existing, err := tx.FindBooking(ctx, attempt.id)
	if err != nil {
		return Booking{}, err
	}
	if err := checkMovable(existing, attempt); err != nil {
		return Booking{}, err
	}
	room, err := tx.FindLiveRoom(ctx, attempt.roomID)
	if err != nil {
		return Booking{}, err
	}
	seat := seatRequest{person: attempt.caller.ID, room: room, slot: attempt.slot, moving: existing.ID, now: attempt.now}
	if err := s.checkSeatFor(ctx, tx, seat); err != nil {
		return Booking{}, err
	}
	moved, err := tx.MoveBooking(ctx, BookingMove{ID: existing.ID, RoomID: attempt.roomID, Slot: attempt.slot})
	if err != nil {
		return Booking{}, err
	}
	if err := releaseSeat(ctx, tx, existing.RoomID, existing.Slot, attempt.now); err != nil {
		return Booking{}, err
	}
	return moved, nil
}

func checkMovable(existing Booking, attempt rescheduleAttempt) error {
	if existing.UserID != attempt.caller.ID {
		return ErrBookingNotFound
	}
	if _, err := nextBookingStatus(existing.Status, eventReschedule); err != nil {
		return err
	}
	if !existing.Slot.Start().After(attempt.now) {
		return ErrBookingStarted
	}
	if existing.RoomID == attempt.roomID && existing.Slot.UnixStart() == attempt.slot.UnixStart() {
		return ErrSameSlot
	}
	return nil
}
