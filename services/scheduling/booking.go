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

func (b Booking) requireConfirmed() error {
	if b.Status != BookingConfirmed {
		return ErrBookingCancelled
	}
	return nil
}

func (b Booking) cancelled(at time.Time) (Booking, error) {
	if err := b.requireConfirmed(); err != nil {
		return Booking{}, err
	}
	b.Status = BookingCancelled
	b.CancelledAt = at.UTC()
	return b, nil
}

func (b Booking) movedTo(room Room, slot SlotStart) (Booking, error) {
	if b.RoomID == room.ID && b.Slot.equal(slot) {
		return Booking{}, ErrSameSlot
	}
	b.RoomID = room.ID
	b.RoomName = room.Name
	b.Slot = slot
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
