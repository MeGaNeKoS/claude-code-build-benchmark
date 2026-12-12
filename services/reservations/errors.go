package reservations

import "errors"

var (
	ErrPermissionRequired      = errors.New("admin permission required")
	ErrNotFound                = errors.New("reservation resource not found")
	ErrRoomNameInUse           = errors.New("active room name is in use")
	ErrStorageUnavailable      = errors.New("reservation storage is unavailable")
	ErrSlotUnavailable         = errors.New("slot is unavailable")
	ErrSlotFull                = errors.New("slot is full")
	ErrBookingOverlap          = errors.New("caller already holds a booking at this instant")
	ErrBookingStarted          = errors.New("booking has already started")
	ErrBookingAlreadyCancelled = errors.New("booking is already cancelled")
	ErrBookingOwnerRequired    = errors.New("booking owner required")
	ErrBookingUnchanged        = errors.New("booking slot is unchanged")
	ErrWaitlistOwnerRequired   = errors.New("waitlist entry owner required")
	ErrWaitlistAlreadyJoined   = errors.New("slot waitlist already joined")
	ErrSlotHasSpace            = errors.New("slot has available seats")
)

type RoomConflict struct {
	RoomID      RoomID
	Slot        OccupiedSlot
	Replacement *RoomSpec
}

func (e *RoomConflict) Error() string {
	return "room change affects future confirmed bookings"
}

type FieldError struct {
	Field  string
	Code   string
	Detail string
}

type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	return "reservation fields are invalid"
}

func invalidField(field, code, detail string) error {
	return &ValidationError{Fields: []FieldError{{Field: field, Code: code, Detail: detail}}}
}
