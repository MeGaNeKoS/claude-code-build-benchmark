package booking

import "errors"

var (
	ErrAdminOnly     = errors.New("only an admin may do this")
	ErrRoomNotFound  = errors.New("no live room has this id")
	ErrRoomNameTaken = errors.New("a live room already has this name")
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
