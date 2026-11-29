package booking

import (
	"errors"
	"testing"
	"time"
)

func TestCheckBookableBoundaries(t *testing.T) {
	t.Parallel()
	slotStart := time.Date(2026, time.January, 5, 10, 0, 0, 0, time.UTC)
	earlierNow := time.Date(2026, time.January, 1, 9, 0, 0, 0, time.UTC)
	openEveryDay := WeeklyHours{}
	for index := range openEveryDay {
		openEveryDay[index] = DayHours{Open: 8, Close: 18}
	}
	withClosedFriday := openEveryDay
	withClosedFriday[time.Friday] = DayHours{Closed: true}
	cases := []struct {
		name  string
		start time.Time
		now   time.Time
		hours WeeklyHours
		want  error
	}{
		{"started at exactly now", slotStart, slotStart, openEveryDay, ErrSlotStarted},
		{"one nanosecond before its start", slotStart, slotStart.Add(-time.Nanosecond), openEveryDay, nil},
		{"exactly 720 hours ahead", slotStart, slotStart.Add(-bookingWindow), openEveryDay, nil},
		{"one second beyond 720 hours", slotStart, slotStart.Add(-bookingWindow - time.Second), openEveryDay, ErrBeyondBookingWindow},
		{"opens at its first hour", time.Date(2026, time.January, 5, 8, 0, 0, 0, time.UTC), earlierNow, openEveryDay, nil},
		{"opens at close minus one", time.Date(2026, time.January, 5, 17, 0, 0, 0, time.UTC), earlierNow, openEveryDay, nil},
		{"closes at the close hour", time.Date(2026, time.January, 5, 18, 0, 0, 0, time.UTC), earlierNow, openEveryDay, ErrOutsideOpeningHours},
		{"starts before opening", time.Date(2026, time.January, 5, 7, 0, 0, 0, time.UTC), earlierNow, openEveryDay, ErrOutsideOpeningHours},
		{"falls on a closed day", time.Date(2026, time.January, 2, 10, 0, 0, 0, time.UTC), earlierNow, withClosedFriday, ErrOutsideOpeningHours},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			slot := mustSlot(t, tc.start, time.UTC)

			err := checkBookable(slot, tc.hours, tc.now, time.UTC)

			if !errors.Is(err, tc.want) {
				t.Fatalf("checkBookable error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestInsideOpeningHoursUsesTheLocalWeekdayAndHour(t *testing.T) {
	t.Parallel()
	newYork := mustLoadZone(t, "America/New_York")
	hours := WeeklyHours{}
	for index := range hours {
		hours[index] = DayHours{Open: 0, Close: 24}
	}
	hours[time.Sunday] = DayHours{Open: 9, Close: 12}
	cases := []struct {
		name  string
		start time.Time
		want  bool
	}{
		{"fall back first 01:00 on a sunday with hours from nine", time.Date(2026, time.November, 1, 5, 0, 0, 0, time.UTC), false},
		{"spring forward 03:00 on a sunday with hours from nine", time.Date(2026, time.March, 8, 7, 0, 0, 0, time.UTC), false},
		{"11:00 local on a sunday inside nine to twelve", time.Date(2026, time.November, 1, 16, 0, 0, 0, time.UTC), true},
		{"12:00 local on a sunday at the close hour", time.Date(2026, time.November, 1, 17, 0, 0, 0, time.UTC), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			slot := mustSlot(t, tc.start, newYork)

			if got := insideOpeningHours(slot, hours, newYork); got != tc.want {
				t.Fatalf("insideOpeningHours = %v, want %v", got, tc.want)
			}
		})
	}
}
