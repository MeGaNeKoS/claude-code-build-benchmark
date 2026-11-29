package booking

import (
	"testing"
	"time"
)

func TestDaySlotsFollowTheLocalDay(t *testing.T) {
	t.Parallel()
	friday := LocalDate{Year: 2026, Month: time.January, Day: 2}
	dstSpring := LocalDate{Year: 2026, Month: time.March, Day: 8}
	dstFall := LocalDate{Year: 2026, Month: time.November, Day: 1}
	cases := []struct {
		name      string
		date      LocalDate
		hours     WeeklyHours
		zone      string
		wantCount int
		wantFirst string
	}{
		{"an ordinary day", friday, everyDayHours(8, 18), "UTC", 10, "2026-01-02T08:00:00Z"},
		{"a closed day", friday, hoursWithClosedFriday(), "UTC", 0, ""},
		{"open zero to twenty four", friday, everyDayHours(0, 24), "UTC", 24, "2026-01-02T00:00:00Z"},
		{"the spring forward day", dstSpring, everyDayHours(0, 24), "America/New_York", 23, "2026-03-08T05:00:00Z"},
		{"the fall back day", dstFall, everyDayHours(0, 24), "America/New_York", 25, "2026-11-01T04:00:00Z"},
		{"a half hour offset zone", friday, everyDayHours(8, 18), "Asia/Kolkata", 10, "2026-01-02T02:30:00Z"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			location := mustLoadZone(t, tc.zone)

			slots := daySlots(tc.date, tc.hours, location)

			if len(slots) != tc.wantCount {
				t.Fatalf("daySlots = %d slots, want %d", len(slots), tc.wantCount)
			}
			if tc.wantCount == 0 {
				return
			}
			if first := slots[0].Start().UTC().Format(time.RFC3339); first != tc.wantFirst {
				t.Errorf("first slot = %s, want %s", first, tc.wantFirst)
			}
		})
	}
}

func everyDayHours(open, closing int) WeeklyHours {
	var hours WeeklyHours
	for index := range hours {
		hours[index] = DayHours{Open: open, Close: closing}
	}
	return hours
}

func hoursWithClosedFriday() WeeklyHours {
	hours := everyDayHours(8, 18)
	hours[time.Friday] = DayHours{Closed: true}
	return hours
}
