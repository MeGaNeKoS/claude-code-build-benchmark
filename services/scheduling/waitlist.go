package scheduling

import (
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
