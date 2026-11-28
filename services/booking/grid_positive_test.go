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

func TestSlotsOnListsEveryOpenStartOfLocalDay(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	rows := []struct {
		name      string
		date      string
		hours     OpeningHours
		wantCount int
	}{
		{"open every hour in june", "2026-06-01", openEveryDay, 24},
		{"spring forward day", "2026-03-29", openEveryDay, 23},
		{"fall back day", "2026-10-25", openEveryDay, 25},
		{"monday open eight to eighteen", "2026-06-01", validHours, 10},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			starts := slotsOn(row.hours, mustLocalDate(t, row.date), berlin)
			if len(starts) != row.wantCount {
				t.Fatalf("slotsOn(%s) has %d slots, want %d: %v", row.date, len(starts), row.wantCount, starts)
			}
		})
	}
}

func TestSlotsOnSpringForwardSkipsTwoOClock(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	starts := slotsOn(openEveryDay, mustLocalDate(t, "2026-03-29"), berlin)
	for _, start := range starts {
		if start.In(berlin).Hour() == 2 {
			t.Fatalf("spring forward day lists %v, which local 02:00 does not exist for", start)
		}
	}
}

func TestSlotsOnFallBackRepeatsTwoOClockOneHourApart(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	starts := slotsOn(openEveryDay, mustLocalDate(t, "2026-10-25"), berlin)
	var twoOClock []time.Time
	for _, start := range starts {
		if start.In(berlin).Hour() == 2 {
			twoOClock = append(twoOClock, start)
		}
	}
	if len(twoOClock) != 2 {
		t.Fatalf("fall back day lists %d local 02:00 slots, want 2", len(twoOClock))
	}
	if gap := twoOClock[1].Sub(twoOClock[0]); gap != time.Hour {
		t.Fatalf("the two 02:00 slots are %v apart, want 1h", gap)
	}
}

func TestSlotsOnMondayStartsAtEightAndEndsAtSeventeen(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	starts := slotsOn(validHours, mustLocalDate(t, "2026-06-01"), berlin)
	if len(starts) == 0 {
		t.Fatal("slotsOn lists no slots for an open Monday")
	}
	if first := starts[0].In(berlin).Hour(); first != 8 {
		t.Fatalf("first slot at %02d:00, want 08:00", first)
	}
	if last := starts[len(starts)-1].In(berlin).Hour(); last != 17 {
		t.Fatalf("last slot at %02d:00, want 17:00", last)
	}
}

func TestLocalDateStringGivesIsoDate(t *testing.T) {
	if got := mustLocalDate(t, "2026-03-29").String(); got != "2026-03-29" {
		t.Fatalf("String() = %q, want 2026-03-29", got)
	}
}
