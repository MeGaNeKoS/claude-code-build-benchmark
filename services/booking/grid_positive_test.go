package booking

import (
	"testing"
	"time"
)

func TestParseLocalDateAcceptsRealDates(t *testing.T) {
	for _, text := range []string{"2026-03-29", "2028-02-29"} {
		t.Run(text, func(t *testing.T) {
			date, err := ParseLocalDate(text)
			if err != nil {
				t.Fatalf("ParseLocalDate(%q): %v", text, err)
			}
			if got := date.midnight.Format("2006-01-02"); got != text {
				t.Fatalf("ParseLocalDate(%q) names %s", text, got)
			}
		})
	}
}

func TestOnHourTrueWhenLocalTimeIsWholeHour(t *testing.T) {
	rows := []struct {
		name    string
		zone    string
		instant string
	}{
		{"berlin with offset", "Europe/Berlin", "2026-06-01T10:00:00+02:00"},
		{"berlin in utc", "Europe/Berlin", "2026-06-01T08:00:00Z"},
		{"kolkata in utc", "Asia/Kolkata", "2026-06-01T04:30:00Z"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			start := mustParseInstant(t, row.instant)
			if !onHour(start, mustLocation(t, row.zone)) {
				t.Fatalf("onHour(%s, %s) = false, want true", row.instant, row.zone)
			}
		})
	}
}

func TestSlotOpenTrueWithinOpeningHours(t *testing.T) {
	rows := []struct {
		name    string
		hours   OpeningHours
		instant string
	}{
		{"monday opening hour", validHours, "2026-06-01T08:00:00Z"},
		{"monday last open hour", validHours, "2026-06-01T17:00:00Z"},
		{"sunday last hour of day", sundayAllDay, "2026-06-07T23:00:00Z"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			start := mustParseInstant(t, row.instant)
			if !slotOpen(row.hours, start, time.UTC) {
				t.Fatalf("slotOpen(%s) = false, want true", row.instant)
			}
		})
	}
}
