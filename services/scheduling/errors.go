package scheduling

import (
	"errors"
	"strings"
)

var (
	ErrForbidden     = errors.New("forbidden")
	ErrRoomNotFound  = errors.New("room not found")
	ErrRoomNameTaken = errors.New("room name taken")

	ErrSlotNotOnGrid         = errors.New("slot not on grid")
	ErrSlotStarted           = errors.New("slot started")
	ErrSlotBeyondHorizon     = errors.New("slot beyond horizon")
	ErrOutsideOpeningHours   = errors.New("outside opening hours")
	ErrAlreadyBookedThatHour = errors.New("already booked that hour")
	ErrSlotFull              = errors.New("slot full")

	ErrBookingNotFound  = errors.New("booking not found")
	ErrBookingCancelled = errors.New("booking cancelled")
	ErrSameSlot         = errors.New("same slot")

	ErrSeatsAvailable = errors.New("seats available")
	ErrAlreadyWaiting = errors.New("already waiting")

	ErrWaitlistTransition = errors.New("waitlist transition refused")

	ErrRoomEditStrandsBookings = errors.New("room edit strands bookings")
	ErrRoomHasFutureBookings   = errors.New("room has future bookings")

	ErrExportRangeTooLong = errors.New("export range too long")
)

type StrandedBookingsError struct {
	Slot SlotStart
}

func (e *StrandedBookingsError) Error() string {
	return ErrRoomEditStrandsBookings.Error()
}

func (e *StrandedBookingsError) Is(target error) bool {
	return target == ErrRoomEditStrandsBookings
}

type FieldProblem struct {
	Field  string
	Reason string
}

func (p FieldProblem) Error() string {
	return p.Field + ": " + p.Reason
}

type InvalidInputError struct {
	Problems []FieldProblem
}

func (e *InvalidInputError) Error() string {
	fields := make([]string, 0, len(e.Problems))
	for _, problem := range e.Problems {
		fields = append(fields, problem.Field)
	}
	return "invalid input in " + strings.Join(fields, ", ")
}
