package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
	"roombooking/services/booking"
)

func TestCancelBookingHandsDecideTheStoredBookingAndWritesItsResult(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 2)
	mustInsertBooking(t, fixture.db, confirmedRowFor("booking-1", "room-1", "account-a", slotAt(10)))
	stored := readListingsOf(t, fixture.store, "account-a")[0].Booking
	cancelledAt := bookingTestNow().Add(time.Hour)
	var seen booking.Booking
	cancel := booking.BookingCancel{
		ID: "booking-1",
		Decide: func(view booking.CancelView) (booking.CancelOutcome, error) {
			seen = view.Current
			cancelled := view.Current
			cancelled.State = booking.StateCancelled
			cancelled.CancelledAt = cancelledAt
			return booking.CancelOutcome{Booking: cancelled}, nil
		},
	}

	returned, err := fixture.store.CancelBooking(context.Background(), cancel)
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if !sameStoredBooking(seen, stored) {
		t.Fatalf("Decide saw %+v, want the stored booking %+v", seen, stored)
	}
	if returned.State != booking.StateCancelled || !returned.CancelledAt.Equal(cancelledAt) {
		t.Fatalf("CancelBooking returned %+v, want cancelled at %v", returned, cancelledAt)
	}
	read := readListingsOf(t, fixture.store, "account-a")[0].Booking
	if read.State != booking.StateCancelled || !read.CancelledAt.Equal(cancelledAt) {
		t.Fatalf("stored booking = %+v, want cancelled at %v", read, cancelledAt)
	}
}

func TestCancelledBookingFreesSeatAndHourForService(t *testing.T) {
	fixture := openTestStore(t)
	seedAccounts(t, fixture.db, "account-a", "account-b")
	mustCreateRoom(t, fixture.store, "room-1", "Meeting", 1)
	mustCreateRoom(t, fixture.store, "room-2", "Lab", 2)
	service := newBookingService(fixture.store, bookingTestNow())
	ctx := context.Background()
	holder := accounts.Caller{ID: "account-a"}
	other := accounts.Caller{ID: "account-b"}

	held, err := service.Book(ctx, holder, "room-1", slotAt(10))
	if err != nil {
		t.Fatalf("Book holder: %v", err)
	}
	if _, err := service.CancelBooking(ctx, holder, held.ID); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if _, err := service.Book(ctx, other, "room-1", slotAt(10)); err != nil {
		t.Fatalf("Book other person into the freed seat: %v", err)
	}
	if _, err := service.Book(ctx, holder, "room-2", slotAt(10)); err != nil {
		t.Fatalf("Book same person into the freed hour in another room: %v", err)
	}
}
