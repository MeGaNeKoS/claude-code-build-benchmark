package booking

import (
	"testing"
	"time"
)

func TestStrandedSlotsListsEverySlotTheEditWouldBreak(t *testing.T) {
	berlin := mustLocation(t, "Europe/Berlin")
	ten := mustParseInstant(t, "2026-11-30T10:00:00+01:00")
	eleven := mustParseInstant(t, "2026-11-30T11:00:00+01:00")
	twelve := mustParseInstant(t, "2026-11-30T12:00:00+01:00")
	fourteen := mustParseInstant(t, "2026-11-30T14:00:00+01:00")
	rows := []struct {
		label  string
		room   Room
		future []SlotCount
		want   []time.Time
	}{
		{
			label:  "capacity one below the booked count",
			room:   labRoom(1, validHours),
			future: []SlotCount{{Start: ten, Confirmed: 2}},
			want:   []time.Time{ten},
		},
		{
			label:  "hours narrowed away from a booked hour",
			room:   labRoom(2, mondayOpenBetween(8, 12)),
			future: []SlotCount{{Start: fourteen, Confirmed: 1}},
			want:   []time.Time{fourteen},
		},
		{
			label:  "day made closed with two booked slots",
			room:   labRoom(2, OpeningHours{}),
			future: []SlotCount{{Start: ten, Confirmed: 1}, {Start: eleven, Confirmed: 1}},
			want:   []time.Time{ten, eleven},
		},
		{
			label:  "slot both over capacity and closed is listed once",
			room:   labRoom(2, OpeningHours{}),
			future: []SlotCount{{Start: ten, Confirmed: 3}},
			want:   []time.Time{ten},
		},
		{
			label:  "stranded slots keep the order they were given in",
			room:   labRoom(2, OpeningHours{}),
			future: []SlotCount{{Start: twelve, Confirmed: 1}, {Start: ten, Confirmed: 1}},
			want:   []time.Time{twelve, ten},
		},
	}
	for _, row := range rows {
		t.Run(row.label, func(t *testing.T) {
			got := strandedSlots(row.room, row.future, berlin)
			if !sameInstants(got, row.want) {
				t.Fatalf("stranded = %v, want %v", got, row.want)
			}
		})
	}
}
