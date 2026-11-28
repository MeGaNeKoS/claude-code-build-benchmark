package booking

import (
	"context"
	"errors"

	"roombooking/services/booking"
)

var ErrBookNotBuilt = errors.New("bookingrepo: book is not built")

func (s *Store) Book(ctx context.Context, write booking.BookingWrite) error {
	return ErrBookNotBuilt
}
