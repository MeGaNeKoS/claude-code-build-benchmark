package scheduling

import (
	"context"

	accountsservice "roombooking/services/accounts"
)

func (s *Service) Reschedule(ctx context.Context, caller accountsservice.AccountID, id BookingID, request BookRequest) (Booking, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart)
	if err != nil {
		return Booking{}, err
	}
	now := s.clock.Now()
	var moved Booking
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		booking, err := s.ownedBooking(ctx, tx, caller, id)
		if err != nil {
			return err
		}
		if err := checkChangeable(booking, now); err != nil {
			return err
		}
		if err := checkDifferentSlot(booking, request.RoomID, slot); err != nil {
			return err
		}
		room, err := s.findBookableRoom(ctx, tx, request.RoomID, slot, now)
		if err != nil {
			return err
		}
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		if err != nil {
			return err
		}
		if err := checkSeatForCaller(withoutMovedBooking(occupancy, booking, slot), room.Capacity); err != nil {
			return err
		}
		updated, err := tx.MoveBooking(ctx, booking.ID, room.ID, slot)
		if err != nil {
			return err
		}
		freedRoom, err := tx.FindActiveRoom(ctx, booking.RoomID)
		if err != nil {
			return err
		}
		if err := fillFreedSeats(ctx, tx, freedRoom, booking.SlotStart, now); err != nil {
			return err
		}
		moved = updated
		return nil
	})
	if err != nil {
		return Booking{}, err
	}
	return moved, nil
}

func withoutMovedBooking(occupancy SlotOccupancy, booking Booking, slot SlotStart) SlotOccupancy {
	if booking.SlotStart.Time().Equal(slot.Time()) {
		occupancy.CallerBookedThisHour = false
	}
	return occupancy
}
