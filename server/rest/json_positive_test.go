package rest

import (
	"testing"
	"time"
)

func TestFormatInstantWritesRFC3339InTheGivenZone(t *testing.T) {
	plusNine := time.FixedZone("test-plus-nine", 9*60*60)
	rows := []struct {
		name     string
		location *time.Location
		want     string
	}{
		{name: "UTC", location: time.UTC, want: "2026-11-29T12:00:00Z"},
		{name: "plus nine", location: plusNine, want: "2026-11-29T21:00:00+09:00"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if got := formatInstant(testStart, row.location); got != row.want {
				t.Fatalf("formatInstant = %q, want %q", got, row.want)
			}
		})
	}
}
