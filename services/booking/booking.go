package booking

import (
	"time"

	"roombooking/services/accounts"
)

type BookingID int64

type BookingStatus string

const (
	StatusConfirmed BookingStatus = "confirmed"
	StatusCancelled BookingStatus = "cancelled"
)

type Booking struct {
	ID          BookingID
	RoomID      RoomID
	UserID      accounts.UserID
	Slot        Slot
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time
}

type StatusChange struct {
	ID     BookingID
	Status BookingStatus
	At     time.Time
}

type NewBooking struct {
	RoomID    RoomID
	UserID    accounts.UserID
	Slot      Slot
	CreatedAt time.Time
}
