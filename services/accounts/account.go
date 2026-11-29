package accounts

import (
	"errors"
	"time"
)

type UserID int64

type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

type Account struct {
	ID        UserID
	Email     Email
	Role      Role
	CreatedAt time.Time
}

var ErrEmailTaken = errors.New("email is already registered")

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

func validationErrorFrom(errs ...error) error {
	var fields []FieldError
	for _, err := range errs {
		var field *FieldError
		if errors.As(err, &field) {
			fields = append(fields, *field)
		}
	}
	if fields == nil {
		return nil
	}
	return &ValidationError{Fields: fields}
}
