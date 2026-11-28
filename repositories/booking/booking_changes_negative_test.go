package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestCancelBookingReturnsNotBuiltWithoutDeciding(t *testing.T) {
	store := openTestStore(t).store
	decided := false
	cancel := booking.BookingCancel{
		ID: "booking-1",
		Decide: func(current booking.Booking) (booking.Booking, error) {
			decided = true
			return current, nil
		},
	}

	_, err := store.CancelBooking(context.Background(), cancel)
	if !errors.Is(err, ErrBookingChangesNotBuilt) {
		t.Fatalf("CancelBooking error = %v, want ErrBookingChangesNotBuilt", err)
	}
	if decided {
		t.Fatal("CancelBooking called Decide before the change is built")
	}
}

func TestRescheduleBookingReturnsNotBuiltWithoutDeciding(t *testing.T) {
	store := openTestStore(t).store
	decided := false
	move := booking.BookingMove{
		ID:     "booking-1",
		RoomID: "room-1",
		Decide: func(view booking.MoveView) (booking.Booking, error) {
			decided = true
			return view.Current, nil
		},
	}

	_, err := store.RescheduleBooking(context.Background(), move)
	if !errors.Is(err, ErrBookingChangesNotBuilt) {
		t.Fatalf("RescheduleBooking error = %v, want ErrBookingChangesNotBuilt", err)
	}
	if decided {
		t.Fatal("RescheduleBooking called Decide before the change is built")
	}
}
