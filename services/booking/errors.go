package booking

import "errors"

var (
	ErrAdminOnly             = errors.New("only an admin may do this")
	ErrRoomNotFound          = errors.New("no live room has this id")
	ErrRoomNameTaken         = errors.New("a live room already has this name")
	ErrRoomHasFutureBookings = errors.New("the room has confirmed bookings for slots not yet started")
	ErrStartNotOnTheHour     = errors.New("the start is not on a local hour")
	ErrSlotStarted           = errors.New("the slot has already started")
	ErrBeyondBookingWindow   = errors.New("the slot is further ahead than the booking window")
	ErrOutsideOpeningHours   = errors.New("the room is not open for this slot")
	ErrSlotFull              = errors.New("the slot has no seat left")
	ErrAlreadyBookedThisHour = errors.New("the person already holds a booking for this hour")
	ErrBookingNotFound       = errors.New("no booking of the caller has this id")
	ErrBookingCancelled      = errors.New("the booking is already cancelled")
	ErrBookingStarted        = errors.New("the booking's slot has already started")
	ErrSameSlot              = errors.New("the booking already holds this room and slot")
)

type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string {
	return e.Field + " " + e.Reason
}

type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "validation failed"
}
