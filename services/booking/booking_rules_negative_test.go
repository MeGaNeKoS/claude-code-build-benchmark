package booking

import (
	"errors"
	"testing"
	"time"
)

func TestCheckBookingRefusesEachRuleInOrder(t *testing.T) {
	rows := []struct {
		name  string
		view  SlotView
		start string
		now   string
		want  error
	}{
		{"off the hour", slotViewWith(validHours, 2, 0, false), "2026-06-01T10:30:00Z", "2026-06-01T07:30:00Z", ErrSlotNotOnHour},
		{"closing hour", slotViewWith(validHours, 2, 0, false), "2026-06-01T18:00:00Z", "2026-06-01T07:30:00Z", ErrSlotClosed},
		{"start exactly now", slotViewWith(validHours, 2, 0, false), "2026-06-01T10:00:00Z", "2026-06-01T10:00:00Z", ErrSlotStarted},
		{"thirty one days ahead", slotViewWith(openEveryDay, 2, 0, false), "2026-07-02T08:00:00Z", "2026-06-01T07:30:00Z", ErrSlotTooFarAhead},
		{"holder already has this hour", slotViewWith(validHours, 2, 0, true), "2026-06-01T10:00:00Z", "2026-06-01T07:30:00Z", ErrAlreadyBookedThisHour},
		{"no free seat", slotViewWith(validHours, 2, 2, false), "2026-06-01T10:00:00Z", "2026-06-01T07:30:00Z", ErrSlotFull},
		{"closed and started", slotViewWith(validHours, 2, 0, false), "2026-06-01T07:00:00Z", "2026-06-01T08:00:00Z", ErrSlotClosed},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := checkBooking(row.view, mustParseInstant(t, row.start), mustParseInstant(t, row.now), time.UTC)
			if !errors.Is(err, row.want) {
				t.Fatalf("checkBooking(%s, now %s) = %v, want %v", row.start, row.now, err, row.want)
			}
		})
	}
}
