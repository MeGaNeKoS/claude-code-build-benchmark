package scheduling

import (
	"time"

	accountsservice "roombooking/services/accounts"
)

type BookingID int64

type BookingStatus string

const (
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID          BookingID
	RoomID      RoomID
	AccountID   accountsservice.AccountID
	SlotStart   SlotStart
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time
}

type NewBooking struct {
	RoomID    RoomID
	AccountID accountsservice.AccountID
	SlotStart SlotStart
	CreatedAt time.Time
}

type SlotOccupancy struct {
	ConfirmedSeats       int
	CallerBookedThisHour bool
}

func checkSeatForCaller(occupancy SlotOccupancy, capacity Capacity) error {
	if occupancy.CallerBookedThisHour {
		return ErrAlreadyBookedThisHour
	}
	if occupancy.ConfirmedSeats >= int(capacity) {
		return ErrSlotFull
	}
	return nil
}
