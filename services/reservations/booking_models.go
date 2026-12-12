package reservations

import (
	"time"

	"room-booking/services/accounts"
)

type BookingID int64

type BookingStatus string

const (
	Confirmed BookingStatus = "confirmed"
	Cancelled BookingStatus = "cancelled"
)

type SlotRequest struct {
	RoomID RoomID
	Start  time.Time
}

type Booking struct {
	ID        BookingID
	RoomID    RoomID
	AccountID accounts.ID
	Slot
	CreatedAt   time.Time
	Status      BookingStatus
	CancelledAt *time.Time
}

type OccupiedSlot struct {
	Start time.Time
	Count int64
}

type DayBooking struct {
	Booking
	Email accounts.Email
}

type DayWindow struct {
	RoomID *RoomID
	From   time.Time
	Until  time.Time
	Now    time.Time
}

type DaySnapshot struct {
	Rooms    []Room
	Bookings []DayBooking
}
