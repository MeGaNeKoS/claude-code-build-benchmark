package scheduling

import (
	"time"

	"roombooking/services/accounts"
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
	RoomName    RoomName
	AccountID   accounts.AccountID
	Slot        SlotStart
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time
}

func (b Booking) cancelled(at time.Time) (Booking, error) {
	if b.Status != BookingConfirmed {
		return Booking{}, ErrBookingCancelled
	}
	b.Status = BookingCancelled
	b.CancelledAt = at.UTC()
	return b, nil
}

type BookingInput struct {
	RoomID    RoomID
	SlotStart time.Time
}

type NewBooking struct {
	RoomID    RoomID
	AccountID accounts.AccountID
	Slot      SlotStart
	CreatedAt time.Time
}
