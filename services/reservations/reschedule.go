package reservations

import (
	"context"
	"time"

	"room-booking/services/accounts"
)

func (s *Service) Reschedule(ctx context.Context, actor accounts.Actor, id BookingID, target SlotRequest) (Booking, error) {
	var moved Booking
	err := s.store.Write(ctx, func(writer Writer) error {
		now := s.now()
		booking, err := changeableBooking(writer, actor.ID, id, now)
		if err != nil {
			return err
		}
		if booking.RoomID == target.RoomID && booking.Start.Equal(target.Start) {
			return ErrBookingUnchanged
		}
		room, err := s.bookableRoom(writer, target, now)
		if err != nil {
			return err
		}
		if err := checkSeat(writer, target, seatRequest{accountID: actor.ID, capacity: room.Capacity, movingBooking: id}); err != nil {
			return err
		}
		if err := writer.MoveBooking(id, target); err != nil {
			return err
		}
		if err := s.releaseSlot(writer, release{slot: SlotRequest{RoomID: booking.RoomID, Start: booking.Start}, now: now}); err != nil {
			return err
		}
		moved = booking
		moved.RoomID = target.RoomID
		moved.Slot = Slot{Start: target.Start, End: target.Start.Add(time.Hour)}
		return nil
	})
	return s.localBooking(moved), err
}
