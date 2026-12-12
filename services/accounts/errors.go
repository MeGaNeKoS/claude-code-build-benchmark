package accounts

import "errors"

var (
	ErrEmailInUse         = errors.New("email is in use")
	ErrStorageUnavailable = errors.New("account storage is unavailable")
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
	return "account fields are invalid"
}
