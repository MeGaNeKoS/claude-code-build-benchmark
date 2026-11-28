package booking

import (
	"fmt"
	"time"

	"roombooking/services/accounts"
)

type EntryID string

type EntryState string

const (
	EntryWaiting   EntryState = "waiting"
	EntryPromoted  EntryState = "promoted"
	EntryWithdrawn EntryState = "withdrawn"
	EntryDropped   EntryState = "dropped"
	EntryExpired   EntryState = "expired"
)

type WaitingEntry struct {
	ID       EntryID
	Account  accounts.AccountID
	RoomID   RoomID
	Start    time.Time
	State    EntryState
	JoinedAt time.Time
	EndedAt  time.Time
}

func (e WaitingEntry) End() time.Time {
	return e.Start.Add(slotLength)
}

type EntryListing struct {
	Entry    WaitingEntry
	RoomName string
}

func entryTransition(current, next EntryState) error {
	switch current {
	case EntryWaiting:
		if isEndingEntryState(next) {
			return nil
		}
		return invalidEntryMove(current, next)
	case EntryPromoted, EntryWithdrawn, EntryDropped, EntryExpired:
		return ErrEntryNotWaiting
	default:
		return invalidEntryMove(current, next)
	}
}

func isEndingEntryState(state EntryState) bool {
	switch state {
	case EntryPromoted, EntryWithdrawn, EntryDropped, EntryExpired:
		return true
	default:
		return false
	}
}

func invalidEntryMove(current, next EntryState) error {
	return fmt.Errorf("booking: waiting entry cannot move from %s to %s", current, next)
}

func endEntry(entry WaitingEntry, next EntryState, at time.Time) (WaitingEntry, error) {
	if err := entryTransition(entry.State, next); err != nil {
		return WaitingEntry{}, err
	}
	entry.State = next
	entry.EndedAt = at
	return entry, nil
}

func dropEntries(entries []WaitingEntry, at time.Time) ([]WaitingEntry, error) {
	return endEntriesAs(entries, EntryDropped, at)
}

func endEntriesAs(entries []WaitingEntry, next EntryState, at time.Time) ([]WaitingEntry, error) {
	ended := make([]WaitingEntry, 0, len(entries))
	for _, entry := range entries {
		endedEntry, err := endEntry(entry, next, at)
		if err != nil {
			return nil, err
		}
		ended = append(ended, endedEntry)
	}
	return ended, nil
}
