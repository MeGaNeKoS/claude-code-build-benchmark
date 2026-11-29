package scheduling

import (
	"fmt"
	"time"

	accountsservice "roombooking/services/accounts"
)

type WaitlistEntryID int64

type WaitlistStatus string

const (
	WaitlistWaiting  WaitlistStatus = "waiting"
	WaitlistPromoted WaitlistStatus = "promoted"
	WaitlistSkipped  WaitlistStatus = "skipped"
)

type WaitlistEntry struct {
	ID        WaitlistEntryID
	RoomID    RoomID
	AccountID accountsservice.AccountID
	SlotStart SlotStart
	Status    WaitlistStatus
	JoinedAt  time.Time
}

type NewWaitlistEntry struct {
	RoomID    RoomID
	AccountID accountsservice.AccountID
	SlotStart SlotStart
	JoinedAt  time.Time
}

type WaitlistEntryWithRoom struct {
	Entry    WaitlistEntry
	RoomName RoomName
}

func checkWaitlistJoinable(occupancy SlotOccupancy, capacity Capacity) error {
	if occupancy.CallerBookedThisHour {
		return ErrAlreadyBookedThisHour
	}
	if occupancy.ConfirmedSeats < int(capacity) {
		return ErrSlotHasFreeSeats
	}
	return nil
}

type WaitlistOutcome int

const (
	WaitlistOutcomePromoted WaitlistOutcome = iota + 1
	WaitlistOutcomeSkipped
)

func waitlistOutcomeFor(occupancy SlotOccupancy) WaitlistOutcome {
	if occupancy.CallerBookedThisHour {
		return WaitlistOutcomeSkipped
	}
	return WaitlistOutcomePromoted
}

func resolveWaitlistEntry(entry WaitlistEntry, outcome WaitlistOutcome) (WaitlistEntry, error) {
	if entry.Status != WaitlistWaiting {
		return WaitlistEntry{}, fmt.Errorf("waitlist entry %d is %q, only a waiting entry can be resolved", entry.ID, entry.Status)
	}
	switch outcome {
	case WaitlistOutcomePromoted:
		entry.Status = WaitlistPromoted
	case WaitlistOutcomeSkipped:
		entry.Status = WaitlistSkipped
	default:
		return WaitlistEntry{}, fmt.Errorf("waitlist entry %d has unknown outcome %d", entry.ID, outcome)
	}
	return entry, nil
}
