package booking

import (
	"time"

	"roombooking/services/accounts"
)

type BookingID string

type State string

const (
	StateConfirmed State = "confirmed"
	StateCancelled State = "cancelled"
)

type Booking struct {
	ID          BookingID
	Account     accounts.AccountID
	RoomID      RoomID
	Start       time.Time
	State       State
	CreatedAt   time.Time
	CancelledAt time.Time
}

func (b Booking) End() time.Time {
	return b.Start.Add(slotLength)
}

type BookingListing struct {
	Booking  Booking
	RoomName string
}
