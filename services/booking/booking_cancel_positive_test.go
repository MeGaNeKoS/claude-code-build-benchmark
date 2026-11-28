package booking

import (
	"context"
	"testing"

	"roombooking/services/accounts"
)

func TestCancelBookingStoresCancelledStateAndTime(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Capacity: 2, Hours: openEveryDay}},
		bookings: []Booking{changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")},
	}
	now := mustParseInstant(t, "2026-06-01T07:30:00Z")
	service := bookingRig(store, now)

	got, err := service.CancelBooking(context.Background(), testCaller, "booking-7")
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if got.State != StateCancelled || !got.CancelledAt.Equal(now) {
		t.Fatalf("CancelBooking returned state %q at %v, want cancelled at %v", got.State, got.CancelledAt, now)
	}
	stored := store.bookings[0]
	if stored.State != StateCancelled || !stored.CancelledAt.Equal(now) {
		t.Fatalf("stored booking has state %q at %v, want cancelled at %v", stored.State, stored.CancelledAt, now)
	}
}

func TestCancelBookingAcceptsStartOneSecondAfterNow(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Capacity: 2, Hours: openEveryDay}},
		bookings: []Booking{changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:01Z")},
	}
	service := bookingRig(store, mustParseInstant(t, "2026-06-01T10:00:00Z"))

	got, err := service.CancelBooking(context.Background(), testCaller, "booking-7")
	if err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}
	if got.State != StateCancelled {
		t.Fatalf("CancelBooking state = %q, want cancelled", got.State)
	}
}

func TestCancelledSeatIsFreeForAnotherPerson(t *testing.T) {
	store := &fakeStore{
		rooms:    []Room{{ID: "room-1", Capacity: 1, Hours: openEveryDay}},
		bookings: []Booking{changeFixture(t, "booking-7", testCaller.ID, "room-1", "2026-06-01T10:00:00Z")},
	}
	service := bookingRig(store, mustParseInstant(t, "2026-06-01T07:30:00Z"))
	if _, err := service.CancelBooking(context.Background(), testCaller, "booking-7"); err != nil {
		t.Fatalf("CancelBooking: %v", err)
	}

	other := accounts.Caller{ID: "account-2"}
	if _, err := service.Book(context.Background(), other, "room-1", mustParseInstant(t, "2026-06-01T10:00:00Z")); err != nil {
		t.Fatalf("Book after cancellation: %v", err)
	}
}
