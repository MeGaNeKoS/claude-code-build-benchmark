package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func confirmedRowFor(id, roomID, accountID string, start time.Time) bookingFixture {
	return bookingFixture{
		id:             id,
		roomID:         roomID,
		accountID:      accountID,
		startSeconds:   start.Unix(),
		state:          "confirmed",
		createdSeconds: bookingTestNow().Unix(),
	}
}

func readListingsOf(t *testing.T, store *Store, account accounts.AccountID) []booking.BookingListing {
	t.Helper()
	listings, err := store.BookingsOf(context.Background(), account, slotAt(0), slotAt(23).Add(time.Hour))
	if err != nil {
		t.Fatalf("BookingsOf(%s): %v", account, err)
	}
	return listings
}

func sameStoredBooking(a, b booking.Booking) bool {
	return a.ID == b.ID &&
		a.Account == b.Account &&
		a.RoomID == b.RoomID &&
		a.State == b.State &&
		a.Start.Equal(b.Start) &&
		a.CreatedAt.Equal(b.CreatedAt) &&
		a.CancelledAt.Equal(b.CancelledAt)
}
