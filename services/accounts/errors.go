package accounts

import "errors"

var (
	ErrInvalidEmail   = errors.New("email is not a plain address")
	ErrPasswordLength = errors.New("password is not 12 to 128 characters")
	ErrEmailTaken     = errors.New("an account with this email already exists")
)
