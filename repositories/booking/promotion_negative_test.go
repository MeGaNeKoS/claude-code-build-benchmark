package booking

import (
	"context"
	"errors"
	"testing"

	"roombooking/services/booking"
)

func TestCancelPromotionRollsBackWhenAnEndedEntryIsMissing(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	promoted := newBookingFor("booking-promoted", "room-1", "account-b", slotAt(10))
	cancel := booking.BookingCancel{
		ID: "booking-1",
		Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
			cancelled := view.Current
			cancelled.State = booking.StateCancelled
			return booking.CancelOutcome{
				Booking: cancelled,
				Promotion: booking.Promotion{
					Bookings: []booking.Booking{promoted},
					Ended:    []booking.WaitingEntry{{ID: "entry-missing", State: booking.EntryPromoted}},
				},
			}, nil
		},
	}

	_, err := fixture.store.CancelBooking(context.Background(), cancel)
	if !errors.Is(err, booking.ErrEntryNotFound) {
		t.Fatalf("CancelBooking error = %v, want ErrEntryNotFound", err)
	}
	read := readListingsOf(t, fixture.store, "account-a")[0].Booking
	if read.State != booking.StateConfirmed {
		t.Fatalf("stored booking state = %s, want confirmed after rollback", read.State)
	}
	if count := storedBookingCount(t, fixture.db, `SELECT COUNT(*) FROM bookings WHERE id = ?`, "booking-promoted"); count != 0 {
		t.Fatalf("promoted booking rows = %d, want none after rollback", count)
	}
}
