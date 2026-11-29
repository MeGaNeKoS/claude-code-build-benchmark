package booking

import (
	"errors"
	"testing"
	"time"
)

func TestNewSlotChecksTheLocalHour(t *testing.T) {
	t.Parallel()
	newYork := mustLoadZone(t, "America/New_York")
	kolkata := mustLoadZone(t, "Asia/Kolkata")
	cases := []struct {
		name     string
		start    time.Time
		location *time.Location
		valid    bool
	}{
		{"on the hour in UTC", time.Date(2026, time.January, 2, 10, 0, 0, 0, time.UTC), time.UTC, true},
		{"one minute past the hour", time.Date(2026, time.January, 2, 10, 1, 0, 0, time.UTC), time.UTC, false},
		{"one second past the hour", time.Date(2026, time.January, 2, 10, 0, 1, 0, time.UTC), time.UTC, false},
		{"one nanosecond past the hour", time.Date(2026, time.January, 2, 10, 0, 0, 1, time.UTC), time.UTC, false},
		{"first 01:00 of the fall back day", time.Date(2026, time.November, 1, 5, 0, 0, 0, time.UTC), newYork, true},
		{"second 01:00 of the fall back day", time.Date(2026, time.November, 1, 6, 0, 0, 0, time.UTC), newYork, true},
		{"03:00 of the spring forward day", time.Date(2026, time.March, 8, 7, 0, 0, 0, time.UTC), newYork, true},
		{"10:00 local in a half hour zone", time.Date(2026, time.January, 2, 4, 30, 0, 0, time.UTC), kolkata, true},
		{"10:30 local in a half hour zone", time.Date(2026, time.January, 2, 5, 0, 0, 0, time.UTC), kolkata, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewSlot(tc.start, tc.location)
			if (err == nil) != tc.valid {
				t.Fatalf("NewSlot(%s) error = %v, want valid = %v", tc.start.Format(time.RFC3339Nano), err, tc.valid)
			}
			if !tc.valid && !errors.Is(err, ErrStartNotOnTheHour) {
				t.Errorf("NewSlot(%s) error = %v, want ErrStartNotOnTheHour", tc.start.Format(time.RFC3339Nano), err)
			}
		})
	}
}

func TestSlotEndsOneHourAfterItStarts(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, time.November, 1, 6, 0, 0, 0, time.UTC)
	slot := mustSlot(t, start, time.UTC)

	if !slot.Start().Equal(start) {
		t.Errorf("Start() = %s, want %s", slot.Start(), start)
	}
	if want := start.Add(time.Hour); !slot.End().Equal(want) {
		t.Errorf("End() = %s, want %s", slot.End(), want)
	}
}

func mustSlot(t testing.TB, start time.Time, location *time.Location) Slot {
	t.Helper()
	slot, err := NewSlot(start, location)
	if err != nil {
		t.Fatalf("NewSlot(%s): %v", start, err)
	}
	return slot
}

func mustLoadZone(t testing.TB, name string) *time.Location {
	t.Helper()
	location, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("load zone %s: %v", name, err)
	}
	return location
}
