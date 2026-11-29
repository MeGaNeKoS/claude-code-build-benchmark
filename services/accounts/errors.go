package accounts

import "errors"

var (
	ErrInvalidEmail   = errors.New("email is not a plain address")
	ErrPasswordLength = errors.New("password is not 12 to 128 characters")
	ErrEmailTaken     = errors.New("an account with this email already exists")

	ErrInvalidCredentials = errors.New("email or password is not correct")
	ErrUnauthenticated    = errors.New("request is not signed in")
	ErrAccountNotFound    = errors.New("no account has this email")
	ErrSessionNotFound    = errors.New("no session has this token")
)
