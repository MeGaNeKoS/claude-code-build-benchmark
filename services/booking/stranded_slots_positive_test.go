package booking

import "testing"

func TestStrandedSlotsListsNothingWhenEveryBookingStillFits(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	rows := []struct {
		label  string
		room   Room
		future []SlotCount
	}{
		{
			label:  "capacity equal to the booked count",
			room:   labRoom(2, validHours),
			future: []SlotCount{{Start: mustParseInstant(t, "2026-11-30T10:00:00+01:00"), Confirmed: 2}},
		},
		{
			label:  "hours narrowed but still covering the booked hour",
			room:   labRoom(2, mondayOpenBetween(8, 12)),
			future: []SlotCount{{Start: mustParseInstant(t, "2026-11-30T10:00:00+01:00"), Confirmed: 1}},
		},
		{
			label: "no future slots",
			room:  labRoom(1, validHours),
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			if got := strandedSlots(row.room, row.future, berlin); len(got) != 0 {
				t.Fatalf("stranded = %v, want none", got)
			}
		})
	}
}
