package booking

import (
	"context"
	"errors"

	"roombooking/services/booking"
)

var ErrBookingChangesNotBuilt = errors.New("bookingrepo: booking changes are not built")

func (s *Store) CancelBooking(_ context.Context, _ booking.BookingCancel) (booking.Booking, error) {
	return booking.Booking{}, ErrBookingChangesNotBuilt
}

func (s *Store) RescheduleBooking(_ context.Context, _ booking.BookingMove) (booking.Booking, error) {
	return booking.Booking{}, ErrBookingChangesNotBuilt
}
