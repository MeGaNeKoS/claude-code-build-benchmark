package scheduling

import (
	"context"

	accountsservice "roombooking/services/accounts"
)

func (s *Service) Cancel(ctx context.Context, caller accountsservice.AccountID, id BookingID) (Booking, error) {
	now := s.clock.Now()
	var cancelled Booking
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		booking, err := s.ownedBooking(ctx, tx, caller, id)
		if err != nil {
			return err
		}
		updated, err := cancelBooking(booking, now)
		if err != nil {
			return err
		}
		if err := tx.SaveCancellation(ctx, updated); err != nil {
			return err
		}
		room, err := tx.FindActiveRoom(ctx, updated.RoomID)
		if err != nil {
			return err
		}
		if err := fillFreedSeats(ctx, tx, room, updated.SlotStart, now); err != nil {
			return err
		}
		cancelled = updated
		return nil
	})
	if err != nil {
		return Booking{}, err
	}
	return cancelled, nil
}

func (s *Service) ownedBooking(ctx context.Context, tx Tx, caller accountsservice.AccountID, id BookingID) (Booking, error) {
	booking, err := tx.FindBooking(ctx, id)
	if err != nil {
		return Booking{}, err
	}
	if !isOwnedBy(booking, caller) {
		return Booking{}, ErrBookingNotFound
	}
	return booking, nil
}
