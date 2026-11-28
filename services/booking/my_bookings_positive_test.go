package booking

import (
	"context"
	"testing"

	"roombooking/services/accounts"
)

func myBookingsStore() *fakeStore {
	return &fakeStore{
		rooms: []Room{{ID: "room-1", Name: "Blue", Capacity: 3, Hours: openEveryDay}},
		bookings: []Booking{
			{ID: "m-today", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
			{ID: "m-day-30", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 10).AddDate(0, 0, 30), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
			{ID: "m-day-31", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 10).AddDate(0, 0, 31), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
			{ID: "m-day-2", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 10).AddDate(0, 0, 2), State: StateCancelled, CreatedAt: juneAt(0, 9)},
			{ID: "other", Account: "account-2", RoomID: "room-1", Start: juneAt(1, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
		},
	}
}

func TestMyBookingsDefaultsToTodayThroughThirtyDays(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myBookingsStore(), &fakeEmails{}, mustParseInstant(t, "2026-06-01T07:30:00Z"))

	listed, err := service.MyBookings(context.Background(), member, nil, nil)
	if err != nil {
		t.Fatalf("MyBookings: %v", err)
	}
	wantIDs := []BookingID{"m-today", "m-day-2", "m-day-30"}
	assertListedIDs(t, listed, wantIDs)
	if listed[0].RoomName != "Blue" {
		t.Fatalf("listing room name = %q, want Blue", listed[0].RoomName)
	}
}

func TestMyBookingsFromOnlyStartsAtThatDayThroughThirtyDaysLater(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myBookingsStore(), &fakeEmails{}, mustParseInstant(t, "2026-06-01T07:30:00Z"))
	from := mustLocalDate(t, "2026-07-02")

	listed, err := service.MyBookings(context.Background(), member, &from, nil)
	if err != nil {
		t.Fatalf("MyBookings: %v", err)
	}
	assertListedIDs(t, listed, []BookingID{"m-day-31"})
}

func TestMyBookingsBothDatesGiveExactlyThatWindow(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myBookingsStore(), &fakeEmails{}, mustParseInstant(t, "2026-06-01T07:30:00Z"))
	from := mustLocalDate(t, "2026-06-01")
	to := mustLocalDate(t, "2026-06-01")

	listed, err := service.MyBookings(context.Background(), member, &from, &to)
	if err != nil {
		t.Fatalf("MyBookings: %v", err)
	}
	assertListedIDs(t, listed, []BookingID{"m-today"})
}

func TestMyBookingsAcceptsRangeOfExactly366Days(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(myBookingsStore(), &fakeEmails{}, mustParseInstant(t, "2026-06-01T07:30:00Z"))
	from := mustLocalDate(t, "2026-06-01")
	to := mustLocalDate(t, "2027-06-02")

	if _, err := service.MyBookings(context.Background(), member, &from, &to); err != nil {
		t.Fatalf("MyBookings over 366 days: %v", err)
	}
}

func assertListedIDs(t *testing.T, listed []BookingListing, want []BookingID) {
	t.Helper()
	if len(listed) != len(want) {
		t.Fatalf("listed %d bookings, want %d: %+v", len(listed), len(want), listed)
	}
	for index, listing := range listed {
		if listing.Booking.ID != want[index] {
			t.Fatalf("listing %d is %s, want %s", index, listing.Booking.ID, want[index])
		}
	}
}
