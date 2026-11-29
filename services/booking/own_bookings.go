package booking

import (
	"context"

	"roombooking/services/accounts"
)

type OwnBooking struct {
	Booking  Booking
	RoomName string
}

func (s *Service) OwnUpcomingBookings(ctx context.Context, caller accounts.Caller) ([]OwnBooking, error) {
	return s.store.ListOwnConfirmedEndingAfter(ctx, caller.ID, s.clock())
}
