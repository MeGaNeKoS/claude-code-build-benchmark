package scheduling

import (
	"context"

	accountsservice "roombooking/services/accounts"
)

type BookingWithRoom struct {
	Booking  Booking
	RoomName RoomName
}

func (s *Service) MyBookings(ctx context.Context, caller accountsservice.AccountID) ([]BookingWithRoom, error) {
	after := earliestUnendedSlotStart(s.clock.Now())
	var bookings []BookingWithRoom
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		listed, err := tx.ConfirmedBookingsOfAccount(ctx, caller, after)
		if err != nil {
			return err
		}
		bookings = listed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return bookings, nil
}
