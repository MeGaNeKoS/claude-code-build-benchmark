package scheduling

import (
	"fmt"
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

func isOwnedBy(booking Booking, caller accountsservice.AccountID) bool {
	return booking.AccountID == caller
}

func checkDifferentSlot(booking Booking, room RoomID, slot SlotStart) error {
	if booking.RoomID == room && booking.SlotStart.Time().Equal(slot.Time()) {
		return ErrRescheduleSameSlot
	}
	return nil
}

func cancelBooking(booking Booking, now time.Time) (Booking, error) {
	if err := checkChangeable(booking, now); err != nil {
		return Booking{}, err
	}
	booking.Status = BookingCancelled
	booking.CancelledAt = now.UTC()
	return booking, nil
}

func checkChangeable(booking Booking, now time.Time) error {
	switch booking.Status {
	case BookingCancelled:
		return ErrBookingCancelled
	case BookingConfirmed:
		if hasStarted(booking.SlotStart, now) {
			return ErrSlotStarted
		}
		return nil
	default:
		return fmt.Errorf("booking %d has unknown status %q", booking.ID, booking.Status)
	}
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
