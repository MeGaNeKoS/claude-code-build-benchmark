package booking

import (
	"context"
	"errors"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

var ErrBookingsNotBuilt = errors.New("bookingrepo: bookings are not built")

func (s *Store) Book(ctx context.Context, write booking.BookingWrite) error {
	return ErrBookingsNotBuilt
}

func (s *Store) ConfirmedBookingsInRoom(ctx context.Context, roomID booking.RoomID, from, to time.Time) ([]booking.Booking, error) {
	return nil, ErrBookingsNotBuilt
}

func (s *Store) BookingsOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]booking.BookingListing, error) {
	return nil, ErrBookingsNotBuilt
}
