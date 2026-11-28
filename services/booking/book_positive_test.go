package booking

import (
	"context"
	"testing"
)

func TestBookStoresConfirmedBookingWhenEveryRulePasses(t *testing.T) {
	store := &fakeStore{rooms: []Room{{ID: "room-1", Capacity: 2, Hours: validHours}}}
	now := mustParseInstant(t, "2026-06-01T07:30:00Z")
	start := mustParseInstant(t, "2026-06-01T10:00:00Z")
	service := bookingRig(store, now)

	booked, err := service.Book(context.Background(), testCaller, "room-1", start)
	if err != nil {
		t.Fatalf("Book: %v", err)
	}
	want := Booking{ID: "booking-1", Account: "account-1", RoomID: "room-1", Start: start, State: StateConfirmed, CreatedAt: now}
	if !sameBooking(booked, want) {
		t.Fatalf("Book returned %+v, want %+v", booked, want)
	}
	if len(store.bookings) != 1 || !sameBooking(store.bookings[0], want) {
		t.Fatalf("store holds %+v, want exactly %+v", store.bookings, want)
	}
}
