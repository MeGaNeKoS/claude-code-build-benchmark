package scheduling

import (
	"errors"
	"time"
)

var (
	ErrInvalidRoomName = errors.New("room name is empty or longer than 100 characters")
	ErrInvalidCapacity = errors.New("room capacity is outside 1 to 1000")
	ErrRoomNameTaken   = errors.New("an active room already has this name")
	ErrRoomNotFound    = errors.New("no active room has this id")

	ErrRoomHasFutureBookings = errors.New("the room has confirmed bookings in slots not started")
	ErrInvalidDateRange      = errors.New("from is after to or the range is longer than 366 days")

	ErrBookingNotFound    = errors.New("no booking of the caller has this id")
	ErrBookingCancelled   = errors.New("booking is already cancelled")
	ErrRescheduleSameSlot = errors.New("the booking already holds this room and slot")
	ErrSlotHasFreeSeats   = errors.New("the slot has a free seat, so it cannot be waited for")
	ErrAlreadyWaiting     = errors.New("caller already waits for this room and slot start")

	ErrSlotNotOnHour         = errors.New("slot start is not a whole hour in the system zone with its offset")
	ErrSlotStarted           = errors.New("slot start is at or before the current time")
	ErrSlotTooFarAhead       = errors.New("slot is beyond the booking horizon")
	ErrOutsideOpeningHours   = errors.New("slot is outside the room's opening hours or the room is closed that day")
	ErrAlreadyBookedThisHour = errors.New("caller already holds a booking at this slot start")
	ErrSlotFull              = errors.New("the room's confirmed bookings fill its capacity for this slot")
)

type InvalidOpeningHoursError struct {
	Weekday string
	Reason  string
}

func (e *InvalidOpeningHoursError) Error() string {
	return e.Weekday + ": " + e.Reason
}

type RoomChangeStrandsBookingsError struct {
	SlotStarts []time.Time
}

func (e *RoomChangeStrandsBookingsError) Error() string {
	return "the room change would strand confirmed bookings"
}
