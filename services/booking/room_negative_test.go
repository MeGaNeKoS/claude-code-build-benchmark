package booking

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCheckRoomRefusesInvalidInputWithOneProblem(t *testing.T) {
	rows := []struct {
		name      string
		input     RoomInput
		wantField string
		wantCode  string
	}{
		{name: "empty name", input: roomInput("", 10, validHours), wantField: "name", wantCode: "name_length"},
		{name: "name of spaces only", input: roomInput("   ", 10, validHours), wantField: "name", wantCode: "name_length"},
		{name: "101 multibyte letters", input: roomInput(strings.Repeat("é", 101), 10, validHours), wantField: "name", wantCode: "name_length"},
		{name: "capacity 0", input: roomInput("Lab", 0, validHours), wantField: "capacity", wantCode: "capacity_range"},
		{name: "capacity 501", input: roomInput("Lab", 501, validHours), wantField: "capacity", wantCode: "capacity_range"},
		{name: "capacity -1", input: roomInput("Lab", -1, validHours), wantField: "capacity", wantCode: "capacity_range"},
		{name: "close before open", input: roomInput("Lab", 10, OpeningHours{time.Monday: {Open: 18, Close: 8}}), wantField: "opening_hours.monday", wantCode: "invalid_hours"},
		{name: "open equal to close", input: roomInput("Lab", 10, OpeningHours{time.Monday: {Open: 8, Close: 8}}), wantField: "opening_hours.monday", wantCode: "invalid_hours"},
		{name: "open before midnight", input: roomInput("Lab", 10, OpeningHours{time.Monday: {Open: -1, Close: 5}}), wantField: "opening_hours.monday", wantCode: "invalid_hours"},
		{name: "close after midnight", input: roomInput("Lab", 10, OpeningHours{time.Monday: {Open: 5, Close: 25}}), wantField: "opening_hours.monday", wantCode: "invalid_hours"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			_, err := checkRoom(row.input)
			var validation *ValidationError
			if !errors.As(err, &validation) {
				t.Fatalf("checkRoom error = %v, want *ValidationError", err)
			}
			if !hasOnlyProblem(validation, row.wantField, row.wantCode) {
				t.Fatalf("problems = %+v, want only %s %s", validation.Fields, row.wantField, row.wantCode)
			}
		})
	}
}
