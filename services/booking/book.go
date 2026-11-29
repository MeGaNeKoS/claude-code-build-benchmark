package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

const noBooking BookingID = 0

type bookingAttempt struct {
	caller accounts.Caller
	roomID RoomID
	slot   Slot
	now    time.Time
}

type seatRequest struct {
	person accounts.UserID
	room   Room
	slot   Slot
	moving BookingID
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
	seat := seatRequest{person: attempt.caller.ID, room: room, slot: attempt.slot, moving: noBooking, now: attempt.now}
	if err := s.checkSeatFor(ctx, tx, seat); err != nil {
		return Booking{}, err
	}
	return tx.InsertBooking(ctx, NewBooking{RoomID: attempt.roomID, UserID: attempt.caller.ID, Slot: attempt.slot, CreatedAt: attempt.now})
}

func (s *Service) checkSeatFor(ctx context.Context, tx Tx, seat seatRequest) error {
	if err := checkBookable(seat.slot, seat.room.Hours, seat.now, s.location); err != nil {
		return err
	}
	held, err := tx.HoldsConfirmedAtExcept(ctx, ConfirmedHold{User: seat.person, Slot: seat.slot, Except: seat.moving})
	if err != nil {
		return err
	}
	if held {
		return ErrAlreadyBookedThisHour
	}
	taken, err := tx.CountConfirmed(ctx, seat.room.ID, seat.slot)
	if err != nil {
		return err
	}
	if taken >= seat.room.Capacity {
		return ErrSlotFull
	}
	return nil
}
