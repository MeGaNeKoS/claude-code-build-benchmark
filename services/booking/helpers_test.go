package booking

import (
	"fmt"
	"testing"
	"time"
)

var testStart = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

var validHours = OpeningHours{time.Monday: {Open: 8, Close: 18}}

func roomInput(name string, capacity int, hours OpeningHours) RoomInput {
	return RoomInput{Name: name, Capacity: capacity, Hours: hours}
}

func newTestService(store Store) *Service {
	issued := 0
	return NewService(Deps{
		Store: store,
		Now:   func() time.Time { return testStart },
		NewID: func() string {
			issued++
			return fmt.Sprintf("room-%d", issued)
		},
		Location: time.UTC,
	})
}

func hasOnlyProblem(validation *ValidationError, field, code string) bool {
	return len(validation.Fields) == 1 && validation.Fields[0] == FieldProblem{Field: field, Code: code}
}

func mustCheckRoom(t *testing.T, input RoomInput) RoomInput {
	t.Helper()
	checked, err := checkRoom(input)
	if err != nil {
		t.Fatalf("checkRoom(%+v): %v", input, err)
	}
	return checked
}
