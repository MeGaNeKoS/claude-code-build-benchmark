package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestBookReturnsNotBuiltAndNeverDecides(t *testing.T) {
	fixture := openTestStore(t)
	decided := false
	write := booking.BookingWrite{
		Booking: booking.Booking{ID: "booking-1", RoomID: "room-1"},
		Decide: func(booking.SlotView) error {
			decided = true
			return nil
		},
	}

	err := fixture.store.Book(context.Background(), write)
	if !errors.Is(err, ErrBookingsNotBuilt) {
		t.Fatalf("Book error = %v, want ErrBookingsNotBuilt", err)
	}
	if decided {
		t.Fatal("Book called Decide on the placeholder")
	}
}

func TestBookingReadsReturnNotBuilt(t *testing.T) {
	fixture := openTestStore(t)
	from := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 1)

	_, roomErr := fixture.store.ConfirmedBookingsInRoom(context.Background(), "room-1", from, to)
	if !errors.Is(roomErr, ErrBookingsNotBuilt) {
		t.Fatalf("ConfirmedBookingsInRoom error = %v, want ErrBookingsNotBuilt", roomErr)
	}
	_, ownErr := fixture.store.BookingsOf(context.Background(), accounts.AccountID("account-1"), from, to)
	if !errors.Is(ownErr, ErrBookingsNotBuilt) {
		t.Fatalf("BookingsOf error = %v, want ErrBookingsNotBuilt", ownErr)
	}
}
