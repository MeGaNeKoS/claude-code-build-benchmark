package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

const lastBookableDay = 30

func (s *Service) Book(ctx context.Context, actor accounts.Actor, target SlotRequest) (Booking, error) {
	var booking Booking
	err := s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		room, err := s.bookableRoom(writer, target, now)
		if err != nil {
			return err
		}
		if err := checkSeat(writer, target, seatRequest{accountID: actor.ID, capacity: room.Capacity}); err != nil {
			return err
		}
		booking = newBooking(actor.ID, target, now)
		booking.ID, err = writer.CreateBooking(booking)
		return err
	})
	return s.localBooking(booking), err
}

func newBooking(accountID accounts.ID, slot SlotRequest, now time.Time) Booking {
	return Booking{
		RoomID: slot.RoomID, AccountID: accountID, Slot: Slot{Start: slot.Start, End: slot.Start.Add(time.Hour)},
		CreatedAt: time.Unix(now.Unix(), 0).UTC(), Status: Confirmed,
	}
}

func (s *Service) bookableRoom(writer Writer, target SlotRequest, now time.Time) (Room, error) {
	start := target.Start.In(s.zone)
	today := dateOf(now.In(s.zone)).wall
	day := dateOf(start).wall
	if !start.After(now) || day.Before(today) || day.After(today.AddDate(0, 0, lastBookableDay)) {
		return Room{}, ErrSlotUnavailable
	}
	room, err := writer.ActiveRoom(target.RoomID)
	if err != nil {
		return Room{}, err
	}
	if !slotIsOpen(room.Ranges, start) {
		return Room{}, ErrSlotUnavailable
	}
	return room, nil
}

type seatRequest struct {
	accountID     accounts.ID
	capacity      int64
	movingBooking BookingID
}

func checkSeat(writer Writer, target SlotRequest, request seatRequest) error {
	holds, err := writer.HoldsBooking(request.accountID, target.Start, request.movingBooking)
	if err != nil {
		return err
	}
	if holds {
		return ErrBookingOverlap
	}
	occupancy, err := writer.Occupancy(target)
	if err != nil {
		return err
	}
	if occupancy >= request.capacity {
		return ErrSlotFull
	}
	return nil
}

func (s *Service) OwnBookings(ctx context.Context, actor accounts.Actor) ([]Booking, error) {
	bookings, err := s.store.OwnBookings(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	for i, booking := range bookings {
		bookings[i] = s.localBooking(booking)
	}
	return bookings, nil
}

func (s *Service) localBooking(booking Booking) Booking {
	booking.Start = booking.Start.In(s.zone)
	booking.End = booking.End.In(s.zone)
	return booking
}

func (s *Service) CancelBooking(ctx context.Context, actor accounts.Actor, id BookingID) error {
	return s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		booking, err := changeableBooking(writer, actor.ID, id, now)
		if err != nil {
			return err
		}
		if err := writer.CancelBooking(booking.ID, now); err != nil {
			return err
		}
		return s.releaseSlot(writer, release{slot: SlotRequest{RoomID: booking.RoomID, Start: booking.Start}, now: now})
	})
}

func changeableBooking(writer Writer, caller accounts.ID, id BookingID, now time.Time) (Booking, error) {
	booking, err := writer.Booking(id)
	if err != nil {
		return Booking{}, err
	}
	if booking.AccountID != caller {
		return Booking{}, ErrBookingOwnerRequired
	}
	if booking.Status == Cancelled {
		return Booking{}, ErrBookingAlreadyCancelled
	}
	if !booking.Start.After(now) {
		return Booking{}, ErrBookingStarted
	}
	return booking, nil
}
