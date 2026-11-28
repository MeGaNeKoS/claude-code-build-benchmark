package booking

import "testing"

func TestTransitionAcceptsConfirmedToConfirmedAndCancelled(t *testing.T) {
	rows := []struct {
		name string
		from State
		to   State
	}{
		{"confirmed to cancelled", StateConfirmed, StateCancelled},
		{"confirmed to confirmed", StateConfirmed, StateConfirmed},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			if err := transition(row.from, row.to); err != nil {
				t.Fatalf("transition(%q, %q) = %v, want nil", row.from, row.to, err)
			}
		})
	}
}
