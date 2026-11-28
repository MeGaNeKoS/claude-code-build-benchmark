package booking

import (
	"context"
	"errors"

	"roombooking/services/booking"
)

var ErrExportNotBuilt = errors.New("booking: export queries are not built in the sqlite store")

func (s *Store) RoomInHistory(_ context.Context, _ booking.RoomID) (booking.Room, error) {
	return booking.Room{}, ErrExportNotBuilt
}

func (s *Store) ExportPage(_ context.Context, _ booking.ExportPage) ([]booking.BookingListing, error) {
	return nil, ErrExportNotBuilt
}
