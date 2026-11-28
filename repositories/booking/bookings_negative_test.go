package booking

import (
	"context"
	"errors"
	"testing"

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
	if !errors.Is(err, ErrBookNotBuilt) {
		t.Fatalf("Book error = %v, want ErrBookNotBuilt", err)
	}
	if decided {
		t.Fatal("Book called Decide on the placeholder")
	}
}
