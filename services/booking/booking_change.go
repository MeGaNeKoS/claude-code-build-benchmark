package booking

import (
	"context"
	"time"

	"roombooking/services/accounts"
)

type CancelView struct {
	Current Booking
	Vacated SlotQueue
}

type CancelOutcome struct {
	Booking   Booking
	Promotion Promotion
}

type BookingCancel struct {
	ID     BookingID
	Decide func(view CancelView) (CancelOutcome, error)
}

type MoveView struct {
	Current Booking
	Target  *SlotView
	Vacated SlotQueue
}

type MoveOutcome struct {
	Booking   Booking
	Dropped   []WaitingEntry
	Promotion Promotion
}

type BookingMove struct {
	ID     BookingID
	RoomID RoomID
	Start  time.Time
	Decide func(view MoveView) (MoveOutcome, error)
}

type moveRequest struct {
	account  accounts.AccountID
	roomID   RoomID
	start    time.Time
	now      time.Time
	location *time.Location
	newID    func() string
}

func (s *Service) CancelBooking(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error) {
	now := s.now()
	decide := func(view CancelView) (CancelOutcome, error) {
		cancelled, err := cancelledBooking(view.Current, caller.ID, now)
		if err != nil {
			return CancelOutcome{}, err
		}
		promotion, err := promote(promotionRequest{queue: view.Vacated, capacity: view.Vacated.Room.Capacity, clock: promotionClock{at: now, newID: s.newID}})
		if err != nil {
			return CancelOutcome{}, err
		}
		return CancelOutcome{Booking: cancelled, Promotion: promotion}, nil
	}
	return s.store.CancelBooking(ctx, BookingCancel{ID: id, Decide: decide})
}

func (s *Service) RescheduleBooking(ctx context.Context, caller accounts.Caller, id BookingID, roomID RoomID, start time.Time) (Booking, error) {
	now := s.now()
	decide := func(view MoveView) (MoveOutcome, error) {
		return movedOutcome(view, moveRequest{account: caller.ID, roomID: roomID, start: start, now: now, location: s.location, newID: s.newID})
	}
	return s.store.RescheduleBooking(ctx, BookingMove{ID: id, RoomID: roomID, Start: start, Decide: decide})
}

func cancelledBooking(current Booking, caller accounts.AccountID, now time.Time) (Booking, error) {
	if current.Account != caller {
		return Booking{}, ErrBookingNotFound
	}
	cancelled, err := advance(current, StateCancelled)
	if err != nil {
		return Booking{}, err
	}
	if !current.Start.After(now) {
		return Booking{}, ErrSlotStarted
	}
	cancelled.CancelledAt = now
	return cancelled, nil
}

func movedOutcome(view MoveView, request moveRequest) (MoveOutcome, error) {
	moved, err := movedBooking(view, request)
	if err != nil {
		return MoveOutcome{}, err
	}
	dropped, err := dropEntries(view.Target.HolderWaiting, request.now)
	if err != nil {
		return MoveOutcome{}, err
	}
	promotion, err := promote(promotionRequest{queue: view.Vacated, capacity: view.Vacated.Room.Capacity, clock: promotionClock{at: request.now, newID: request.newID}})
	if err != nil {
		return MoveOutcome{}, err
	}
	return MoveOutcome{Booking: moved, Dropped: dropped, Promotion: promotion}, nil
}

func movedBooking(view MoveView, request moveRequest) (Booking, error) {
	current := view.Current
	if current.Account != request.account {
		return Booking{}, ErrBookingNotFound
	}
	moved, err := advance(current, StateConfirmed)
	if err != nil {
		return Booking{}, err
	}
	if !current.Start.After(request.now) {
		return Booking{}, ErrSlotStarted
	}
	if current.RoomID == request.roomID && current.Start.Equal(request.start) {
		return Booking{}, ErrRescheduleUnchanged
	}
	if view.Target == nil {
		return Booking{}, ErrRoomNotFound
	}
	if err := checkBooking(*view.Target, request.start, request.now, request.location); err != nil {
		return Booking{}, err
	}
	moved.RoomID = request.roomID
	moved.Start = request.start
	return moved, nil
}
