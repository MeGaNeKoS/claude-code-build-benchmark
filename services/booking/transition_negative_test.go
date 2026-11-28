package booking

import (
	"errors"
	"strings"
	"testing"
)

const unknownState State = "archived"

func TestTransitionRefusesAnyMoveFromCancelled(t *testing.T) {
	rows := []struct {
		name string
		to   State
	}{
		{"cancelled to confirmed", StateConfirmed},
		{"cancelled to cancelled", StateCancelled},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := transition(StateCancelled, row.to)
			if !errors.Is(err, ErrBookingCancelled) {
				t.Fatalf("transition(cancelled, %q) = %v, want ErrBookingCancelled", row.to, err)
			}
		})
	}
}

func TestTransitionNamesBothStatesForAnUnknownState(t *testing.T) {
	rows := []struct {
		name string
		from State
		to   State
	}{
		{"confirmed to unknown", StateConfirmed, unknownState},
		{"unknown to confirmed", unknownState, StateConfirmed},
		{"unknown to cancelled", unknownState, StateCancelled},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			err := transition(row.from, row.to)
			if err == nil {
				t.Fatalf("transition(%q, %q) = nil, want an error", row.from, row.to)
			}
			if !strings.Contains(err.Error(), string(row.from)) || !strings.Contains(err.Error(), string(row.to)) {
				t.Fatalf("transition(%q, %q) error %q does not name both states", row.from, row.to, err)
			}
		})
	}
}
