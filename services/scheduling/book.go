package scheduling

import (
	"context"
	"time"

	accountsservice "roombooking/services/accounts"
)

type BookRequest struct {
	RoomID    RoomID
	SlotStart time.Time
}

func (s *Service) Book(ctx context.Context, caller accountsservice.AccountID, request BookRequest) (Booking, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart)
	if err != nil {
		return Booking{}, err
	}
	now := s.clock.Now()
	var booking Booking
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := s.findBookableRoom(ctx, tx, request.RoomID, slot, now)
		if err != nil {
			return err
		}
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		if err != nil {
			return err
		}
		if err := checkSeatForCaller(occupancy, room.Capacity); err != nil {
			return err
		}
		inserted, err := tx.InsertBooking(ctx, NewBooking{
			RoomID:    room.ID,
			AccountID: caller,
			SlotStart: slot,
			CreatedAt: now,
		})
		if err != nil {
			return err
		}
		booking = inserted
		return nil
	})
	if err != nil {
		return Booking{}, err
	}
	return booking, nil
}

func (s *Service) findBookableRoom(ctx context.Context, tx Tx, id RoomID, slot SlotStart, now time.Time) (Room, error) {
	room, err := tx.FindActiveRoom(ctx, id)
	if err != nil {
		return Room{}, err
	}
	if err := s.grid.CheckBookableSlot(room.Hours, slot, now); err != nil {
		return Room{}, err
	}
	return room, nil
}
