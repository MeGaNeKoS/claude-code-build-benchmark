package booking

import (
	"testing"
	"time"
)

func TestCheckBookingAcceptsSlotThatPassesEveryRule(t *testing.T) {
	rows := []struct {
		name  string
		view  SlotView
		start string
		now   string
	}{
		{"one free seat", slotViewWith(validHours, 2, 1, false), "2026-06-01T10:00:00Z", "2026-06-01T07:30:00Z"},
		{"one second before start", slotViewWith(validHours, 2, 0, false), "2026-06-01T10:00:00Z", "2026-06-01T09:59:59Z"},
		{"thirty days ahead at ten", slotViewWith(openEveryDay, 2, 0, false), "2026-07-01T10:00:00Z", "2026-06-01T07:30:00Z"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := checkBooking(row.view, mustParseInstant(t, row.start), mustParseInstant(t, row.now), time.UTC)
			if err != nil {
				t.Fatalf("checkBooking(%s, now %s) = %v, want nil", row.start, row.now, err)
			}
		})
	}
}
