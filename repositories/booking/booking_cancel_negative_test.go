package booking

import (
	"context"
	"errors"
	"testing"
	"time"

	"roombooking/services/booking"
)

func TestCancelBookingReturnsDecideErrorAndWritesNothing(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	cancel := booking.BookingCancel{
		ID: "booking-1",
		Decide: func(booking.CancelView) (booking.CancelOutcome, error) {
			return booking.CancelOutcome{}, errRefusedByRule
		},
	}

	_, err := fixture.store.CancelBooking(context.Background(), cancel)
	if !errors.Is(err, errRefusedByRule) {
		t.Fatalf("CancelBooking error = %v, want the Decide error unchanged", err)
	}
	read := readListingsOf(t, fixture.store, "account-a")[0].Booking
	if read.State != booking.StateConfirmed || !read.CancelledAt.IsZero() {
		t.Fatalf("stored booking = %+v, want confirmed and not cancelled", read)
	}
}

func TestCancelBookingRefusesUnknownIDWithoutDeciding(t *testing.T) {
	fixture := openTestStore(t)
	decided := false
	cancel := booking.BookingCancel{
		ID: "booking-missing",
		Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
			decided = true
			return booking.CancelOutcome{Booking: view.Current}, nil
		},
	}

	_, err := fixture.store.CancelBooking(context.Background(), cancel)
	if !errors.Is(err, booking.ErrBookingNotFound) {
		t.Fatalf("CancelBooking error = %v, want ErrBookingNotFound", err)
	}
	if decided {
		t.Fatal("CancelBooking called Decide for an unknown booking")
	}
}

func TestCancelBookingReturnsStorageBusyWhileWriteLockIsHeld(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	holdWriteLock(t, fixture.path)
	decided := false
	cancel := booking.BookingCancel{
		ID: "booking-1",
		Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
			decided = true
			return booking.CancelOutcome{Booking: view.Current}, nil
		},
	}

	results := callsWithin(t, 15*time.Second, []func() error{
		func() error {
			_, err := fixture.store.CancelBooking(context.Background(), cancel)
			return err
		},
	})

	if !errors.Is(results[0], booking.ErrStorageBusy) {
		t.Fatalf("CancelBooking error = %v, want ErrStorageBusy", results[0])
	}
	if decided {
		t.Fatal("CancelBooking called Decide without the write lock")
	}
}
