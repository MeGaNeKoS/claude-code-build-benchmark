package booking

import (
	"fmt"
	"testing"
	"time"
	_ "time/tzdata"

	"roombooking/services/accounts"
)

var testStart = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

var validHours = OpeningHours{time.Monday: {Open: 8, Close: 18}}

var sundayAllDay = OpeningHours{time.Sunday: {Open: 0, Close: 24}}

var openEveryDay = OpeningHours{
	time.Sunday:    {Open: 0, Close: 24},
	time.Monday:    {Open: 0, Close: 24},
	time.Tuesday:   {Open: 0, Close: 24},
	time.Wednesday: {Open: 0, Close: 24},
	time.Thursday:  {Open: 0, Close: 24},
	time.Friday:    {Open: 0, Close: 24},
	time.Saturday:  {Open: 0, Close: 24},
}

var testCaller = accounts.Caller{ID: "account-1"}

func bookingRig(store Store, now time.Time) *Service {
	return rigWithEmails(store, &fakeEmails{}, now)
}

func rigWithEmails(store Store, emails EmailDirectory, now time.Time) *Service {
	return NewService(Deps{
		Store:    store,
		Now:      func() time.Time { return now },
		NewID:    func() string { return "booking-1" },
		Location: time.UTC,
		Emails:   emails,
	})
}

func sameBooking(got, want Booking) bool {
	return got.ID == want.ID &&
		got.Account == want.Account &&
		got.RoomID == want.RoomID &&
		got.State == want.State &&
		got.Start.Equal(want.Start) &&
		got.CreatedAt.Equal(want.CreatedAt)
}

func slotViewWith(hours OpeningHours, capacity, confirmed int, holderHasHour bool) SlotView {
	return SlotView{
		Room:          Room{ID: "room-1", Capacity: capacity, Hours: hours},
		Confirmed:     confirmed,
		HolderHasHour: holderHasHour,
	}
}

func mustParseInstant(t *testing.T, text string) time.Time {
	t.Helper()
	instant, err := time.Parse(time.RFC3339Nano, text)
	if err != nil {
		t.Fatalf("time.Parse(%q): %v", text, err)
	}
	return instant
}

func mustLocalDate(t *testing.T, text string) LocalDate {
	t.Helper()
	date, err := ParseLocalDate(text)
	if err != nil {
		t.Fatalf("ParseLocalDate(%q): %v", text, err)
	}
	return date
}

func mustLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("time.LoadLocation(%q): %v", name, err)
	}
	return location
}

func roomInput(name string, capacity int, hours OpeningHours) RoomInput {
	return RoomInput{Name: name, Capacity: capacity, Hours: hours}
}

func newTestService(store Store) *Service {
	issued := 0
	return NewService(Deps{
		Store: store,
		Now:   func() time.Time { return testStart },
		NewID: func() string {
			issued++
			return fmt.Sprintf("room-%d", issued)
		},
		Location: time.UTC,
	})
}

func hasOnlyProblem(validation *ValidationError, field, code string) bool {
	return len(validation.Fields) == 1 && validation.Fields[0] == FieldProblem{Field: field, Code: code}
}

func mustCheckRoom(t *testing.T, input RoomInput) RoomInput {
	t.Helper()
	checked, err := checkRoom(input)
	if err != nil {
		t.Fatalf("checkRoom(%+v): %v", input, err)
	}
	return checked
}
