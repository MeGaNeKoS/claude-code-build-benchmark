package booking

import (
	"fmt"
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

func transition(current, next State) error {
	switch {
	case current == StateConfirmed && (next == StateConfirmed || next == StateCancelled):
		return nil
	case current == StateCancelled:
		return ErrBookingCancelled
	}
	return fmt.Errorf("booking: cannot move from %q to %q", current, next)
}

func advance(current Booking, next State) (Booking, error) {
	if err := transition(current.State, next); err != nil {
		return Booking{}, err
	}
	current.State = next
	return current, nil
}

type BookingListing struct {
	Booking  Booking
	RoomName string
}
