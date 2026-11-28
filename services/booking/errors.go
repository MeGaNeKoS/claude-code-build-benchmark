package booking

import "errors"

var (
	ErrRoomNotFound  = errors.New("booking: room not found")
	ErrRoomNameTaken = errors.New("booking: room name already taken")
	ErrStorageBusy   = errors.New("booking: storage busy")
)

const (
	fieldName         = "name"
	fieldCapacity     = "capacity"
	fieldOpeningHours = "opening_hours"
	codeNameLength    = "name_length"
	codeCapacityRange = "capacity_range"
	codeInvalidHours  = "invalid_hours"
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
