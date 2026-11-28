package booking

import (
	"context"
	"testing"
	"time"

	"roombooking/services/accounts"
)

func juneAt(day, hour int) time.Time {
	return time.Date(2026, time.June, day, hour, 0, 0, 0, time.UTC)
}

var dayViewBookings = []Booking{
	{ID: "b-1", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9)},
	{ID: "b-2", Account: "account-2", RoomID: "room-1", Start: juneAt(1, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9).Add(time.Minute)},
	{ID: "b-3", Account: "account-3", RoomID: "room-1", Start: juneAt(1, 11), State: StateConfirmed, CreatedAt: juneAt(0, 9).Add(2 * time.Minute)},
	{ID: "b-4", Account: "account-1", RoomID: "room-1", Start: juneAt(1, 12), State: StateCancelled, CreatedAt: juneAt(0, 9).Add(3 * time.Minute)},
	{ID: "b-5", Account: "account-1", RoomID: "room-2", Start: juneAt(1, 10), State: StateConfirmed, CreatedAt: juneAt(0, 9).Add(4 * time.Minute)},
}

func dayViewStore() *fakeStore {
	return &fakeStore{
		rooms: []Room{
			{ID: "room-1", Name: "Blue", Capacity: 3, Hours: validHours},
			{ID: "room-2", Name: "Green", Capacity: 3, Hours: validHours},
		},
		bookings: append([]Booking(nil), dayViewBookings...),
	}
}

func TestMemberDayViewCountsConfirmedSeatsPerSlot(t *testing.T) {
	member := accounts.Caller{ID: "account-1", Role: accounts.RoleMember}
	service := rigWithEmails(dayViewStore(), &fakeEmails{}, mustParseInstant(t, "2026-05-31T12:00:00Z"))

	slots, err := service.DayView(context.Background(), member, "room-1", mustLocalDate(t, "2026-06-01"))
	if err != nil {
		t.Fatalf("DayView: %v", err)
	}
	if len(slots) != 10 {
		t.Fatalf("DayView has %d slots, want 10", len(slots))
	}
	wantTaken := map[int]int{10: 2, 11: 1}
	for _, slot := range slots {
		hour := slot.Start.Hour()
		if slot.Taken != wantTaken[hour] {
			t.Fatalf("slot %02d:00 has Taken %d, want %d", hour, slot.Taken, wantTaken[hour])
		}
		if slot.Capacity != 3 || slot.End.Sub(slot.Start) != time.Hour {
			t.Fatalf("slot %02d:00 has capacity %d and end %v", hour, slot.Capacity, slot.End)
		}
		if slot.Bookings != nil {
			t.Fatalf("member sees bookings at %02d:00: %+v", hour, slot.Bookings)
		}
	}
}

func TestAdminDayViewListsBookingEmailsInOneDirectoryCall(t *testing.T) {
	admin := accounts.Caller{ID: "admin-1", Role: accounts.RoleAdmin}
	emails := &fakeEmails{emails: map[accounts.AccountID]accounts.Email{
		"account-1": "ann@example.test",
		"account-2": "bo@example.test",
		"account-3": "cy@example.test",
	}}
	service := rigWithEmails(dayViewStore(), emails, mustParseInstant(t, "2026-05-31T12:00:00Z"))

	slots, err := service.DayView(context.Background(), admin, "room-1", mustLocalDate(t, "2026-06-01"))
	if err != nil {
		t.Fatalf("DayView: %v", err)
	}
	if len(emails.calls) != 1 || len(emails.calls[0]) != 3 {
		t.Fatalf("directory calls = %v, want one call with three accounts", emails.calls)
	}
	byHour := map[int]DaySlot{}
	for _, slot := range slots {
		byHour[slot.Start.Hour()] = slot
	}
	wantTen := []SlotBooking{{ID: "b-1", Email: "ann@example.test"}, {ID: "b-2", Email: "bo@example.test"}}
	if got := byHour[10].Bookings; len(got) != 2 || got[0] != wantTen[0] || got[1] != wantTen[1] {
		t.Fatalf("10:00 bookings = %+v, want %+v", got, wantTen)
	}
	if got := byHour[9].Bookings; got == nil || len(got) != 0 {
		t.Fatalf("09:00 bookings = %#v, want an empty non nil list", got)
	}
}
