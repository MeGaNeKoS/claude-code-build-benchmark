package accounts

import (
	"errors"
	"time"
)

var (
	ErrEmailInUse           = errors.New("email is in use")
	ErrStorageUnavailable   = errors.New("account storage is unavailable")
	ErrInvalidCredentials   = errors.New("invalid credentials")
	ErrAuthorizationInvalid = errors.New("invalid bearer session")
	errAdminEmailMismatch   = errors.New("ROOM_BOOKING_ADMIN_EMAIL differs from the stored admin email")
	errAdminMemberCollision = errors.New("ROOM_BOOKING_ADMIN_EMAIL belongs to a member")
	errAdminChanged         = errors.New("stored admin changed during startup")
)

type RateLimited struct {
	Remaining time.Duration
}

func (e *RateLimited) Error() string {
	return "sign in limit reached"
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
	return "account fields are invalid"
}
