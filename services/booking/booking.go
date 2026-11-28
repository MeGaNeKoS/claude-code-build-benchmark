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

type BookingListing struct {
	Booking  Booking
	RoomName string
}
