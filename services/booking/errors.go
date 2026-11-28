package booking

import "errors"

var (
	ErrRoomNotFound          = errors.New("booking: room not found")
	ErrRoomNameTaken         = errors.New("booking: room name already taken")
	ErrStorageBusy           = errors.New("booking: storage busy")
	ErrInvalidDate           = errors.New("booking: invalid local date")
	ErrSlotNotOnHour         = errors.New("booking: slot does not start on the hour")
	ErrSlotClosed            = errors.New("booking: slot is outside opening hours")
	ErrSlotStarted           = errors.New("booking: slot has started")
	ErrSlotTooFarAhead       = errors.New("booking: slot is too far ahead")
	ErrAlreadyBookedThisHour = errors.New("booking: already booked this hour")
	ErrSlotFull              = errors.New("booking: slot is full")
	ErrRoomHasFutureBookings = errors.New("booking: room has future bookings")
	ErrBookingNotFound       = errors.New("booking: booking not found")
	ErrBookingCancelled      = errors.New("booking: booking is cancelled")
	ErrRescheduleUnchanged   = errors.New("booking: reschedule keeps the same room and start")
	ErrSlotHasFreeSeats      = errors.New("booking: slot has free seats")
	ErrAlreadyWaiting        = errors.New("booking: already waiting for this slot")
	ErrEntryNotFound         = errors.New("booking: waiting entry not found")
	ErrEntryNotWaiting       = errors.New("booking: waiting entry is not waiting")
)

const (
	fieldName         = "name"
	fieldCapacity     = "capacity"
	fieldOpeningHours = "opening_hours"
	codeNameLength    = "name_length"
	codeCapacityRange = "capacity_range"
	codeInvalidHours  = "invalid_hours"
	fieldFrom         = "from"
	fieldTo           = "to"
	codeRequired      = "required"
	codeBeforeFrom    = "before_from"
	codeRangeTooLong  = "range_too_long"
)

type FieldProblem struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldProblem
}

func (e *ValidationError) Error() string {
	return "booking: invalid input"
}
