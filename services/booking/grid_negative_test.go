package booking

import (
	"errors"
	"testing"
	"time"
)

func TestParseLocalDateRefusesAnythingElse(t *testing.T) {
	for _, text := range []string{"2026-02-29", "2026-13-01", "2026-1-05", "26-01-05", "2026-01-05T00:00", ""} {
		t.Run(text, func(t *testing.T) {
			if _, err := ParseLocalDate(text); !errors.Is(err, ErrInvalidDate) {
				t.Fatalf("ParseLocalDate(%q) error = %v, want ErrInvalidDate", text, err)
			}
		})
	}
}

func TestOnHourFalseWhenLocalTimeIsOffTheHour(t *testing.T) {
	rows := []struct {
		name    string
		zone    string
		instant string
	}{
		{"berlin one minute late", "Europe/Berlin", "2026-06-01T10:01:00+02:00"},
		{"berlin one second late", "Europe/Berlin", "2026-06-01T10:00:01+02:00"},
		{"berlin half second late", "Europe/Berlin", "2026-06-01T10:00:00.5+02:00"},
		{"kolkata half hour off", "Asia/Kolkata", "2026-06-01T04:00:00Z"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			start := mustParseInstant(t, row.instant)
			if onHour(start, mustLocation(t, row.zone)) {
				t.Fatalf("onHour(%s, %s) = true, want false", row.instant, row.zone)
			}
		})
	}
}

func TestSlotOpenFalseOutsideOpeningHours(t *testing.T) {
	rows := []struct {
		name    string
		hours   OpeningHours
		instant string
	}{
		{"monday closing hour", validHours, "2026-06-01T18:00:00Z"},
		{"monday before opening", validHours, "2026-06-01T07:00:00Z"},
		{"tuesday with no hours", validHours, "2026-06-02T10:00:00Z"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			start := mustParseInstant(t, row.instant)
			if slotOpen(row.hours, start, time.UTC) {
				t.Fatalf("slotOpen(%s) = true, want false", row.instant)
			}
		})
	}
}

func TestSlotsOnIsEmptyWhenDayIsClosed(t *testing.T) {
	starts := slotsOn(validHours, mustLocalDate(t, "2026-06-02"), mustLocation(t, "Europe/Berlin"))
	if len(starts) != 0 {
		t.Fatalf("closed Tuesday lists %v, want none", starts)
	}
}
