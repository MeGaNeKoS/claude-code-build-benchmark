package booking

import (
	"errors"
	"strings"
	"testing"
	"time"

	"roombooking/services/accounts"
)

const unknownEntryState EntryState = "unknown"

func TestEntryTransitionRefusesFinalStatesAndUnknownMoves(t *testing.T) {
	allStates := append([]EntryState{EntryWaiting, unknownEntryState}, finalEntryStates...)
	for _, from := range finalEntryStates {
		for _, to := range allStates {
			t.Run(string(from)+" to "+string(to), func(t *testing.T) {
				err := entryTransition(from, to)
				if !errors.Is(err, ErrEntryNotWaiting) {
					t.Fatalf("entryTransition(%s, %s) = %v, want ErrEntryNotWaiting", from, to, err)
				}
			})
		}
	}
	for _, to := range allStates {
		t.Run("waiting to "+string(to), func(t *testing.T) {
			if to == EntryWaiting || !isFinalEntryState(to) {
				assertNamedEntryRefusal(t, EntryWaiting, to)
			}
		})
	}
	for _, to := range allStates {
		t.Run(string(unknownEntryState)+" to "+string(to), func(t *testing.T) {
			assertNamedEntryRefusal(t, unknownEntryState, to)
		})
	}
}

func TestEndEntryRefusesAFinalEntry(t *testing.T) {
	at := time.Date(2026, time.June, 1, 8, 0, 0, 0, time.UTC)
	for _, state := range finalEntryStates {
		t.Run(string(state), func(t *testing.T) {
			entry := entryAt("entry-1", accounts.AccountID("account-1"), "room-1", juneAt(2, 10), state)

			_, err := endEntry(entry, EntryWithdrawn, at)
			if !errors.Is(err, ErrEntryNotWaiting) {
				t.Fatalf("endEntry(%s, withdrawn) = %v, want ErrEntryNotWaiting", state, err)
			}
		})
	}
}

func assertNamedEntryRefusal(t *testing.T, from, to EntryState) {
	t.Helper()
	err := entryTransition(from, to)
	if err == nil {
		t.Fatalf("entryTransition(%s, %s) = nil, want an error", from, to)
	}
	if errors.Is(err, ErrEntryNotWaiting) {
		t.Fatalf("entryTransition(%s, %s) = %v, want an error naming both states", from, to, err)
	}
	if !strings.Contains(err.Error(), string(from)) || !strings.Contains(err.Error(), string(to)) {
		t.Fatalf("entryTransition(%s, %s) = %q, want both states named", from, to, err)
	}
}

func isFinalEntryState(state EntryState) bool {
	for _, final := range finalEntryStates {
		if state == final {
			return true
		}
	}
	return false
}
