package booking

import (
	"testing"
	"time"

	"roombooking/services/accounts"
)

var finalEntryStates = []EntryState{EntryPromoted, EntryWithdrawn, EntryDropped, EntryExpired}

func TestEntryTransitionAcceptsWaitingToEachFinalState(t *testing.T) {
	for _, next := range finalEntryStates {
		t.Run(string(next), func(t *testing.T) {
			if err := entryTransition(EntryWaiting, next); err != nil {
				t.Fatalf("entryTransition(waiting, %s) = %v, want nil", next, err)
			}
		})
	}
}

func TestEndEntryEndsAWaitingEntryAtTheInstant(t *testing.T) {
	at := time.Date(2026, time.June, 1, 8, 0, 0, 0, time.UTC)
	for _, next := range finalEntryStates {
		t.Run(string(next), func(t *testing.T) {
			entry := entryAt("entry-1", accounts.AccountID("account-1"), "room-1", juneAt(2, 10), EntryWaiting)

			ended, err := endEntry(entry, next, at)
			if err != nil {
				t.Fatalf("endEntry(waiting, %s): %v", next, err)
			}
			if ended.State != next || !ended.EndedAt.Equal(at) || ended.ID != "entry-1" {
				t.Fatalf("endEntry = %+v, want ID entry-1, state %s, ended at %s", ended, next, at)
			}
		})
	}
}
