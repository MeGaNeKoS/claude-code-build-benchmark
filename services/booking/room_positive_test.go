package booking

import (
	"strings"
	"testing"
	"time"
)

func TestCheckRoomAcceptsValidInput(t *testing.T) {
	rows := []struct {
		name     string
		input    RoomInput
		wantName string
	}{
		{name: "one character name", input: roomInput("L", 10, validHours), wantName: "L"},
		{name: "100 multibyte letters", input: roomInput(strings.Repeat("é", 100), 10, validHours), wantName: strings.Repeat("é", 100)},
		{name: "surrounding spaces trimmed", input: roomInput("  Lab  ", 10, validHours), wantName: "Lab"},
		{name: "capacity 1", input: roomInput("Lab", 1, validHours), wantName: "Lab"},
		{name: "capacity 500", input: roomInput("Lab", 500, validHours), wantName: "Lab"},
		{name: "hours from 0 to 24", input: roomInput("Lab", 10, OpeningHours{time.Monday: {Open: 0, Close: 24}}), wantName: "Lab"},
		{name: "no weekday open", input: roomInput("Lab", 10, OpeningHours{}), wantName: "Lab"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			checked := mustCheckRoom(t, row.input)
			if checked.Name != row.wantName {
				t.Fatalf("checked name = %q, want %q", checked.Name, row.wantName)
			}
		})
	}
}
