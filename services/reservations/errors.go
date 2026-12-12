package reservations

import "errors"

var (
	ErrPermissionRequired = errors.New("admin permission required")
	ErrNotFound           = errors.New("reservation resource not found")
	ErrRoomNameInUse      = errors.New("active room name is in use")
	ErrStorageUnavailable = errors.New("reservation storage is unavailable")
)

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
