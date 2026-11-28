package accounts

import (
	"errors"
	"time"
)

var (
	ErrInvalidEmail       = errors.New("accounts: invalid email")
	ErrEmailTaken         = errors.New("accounts: email already has an account")
	ErrAccountNotFound    = errors.New("accounts: account not found")
	ErrSessionNotFound    = errors.New("accounts: session not found")
	ErrInvalidCredentials = errors.New("accounts: invalid credentials")
	ErrUnauthenticated    = errors.New("accounts: not signed in")
	ErrBusy               = errors.New("accounts: too many password checks running")
	ErrStorageBusy        = errors.New("accounts: storage busy")

	errInvalidDeps           = errors.New("accounts: invalid deps")
	errMalformedPasswordHash = errors.New("accounts: malformed password hash")
)

const (
	fieldEmail         = "email"
	fieldPassword      = "password"
	codeInvalidEmail   = "invalid_email"
	codePasswordLength = "password_length"
)

type FieldProblem struct {
	Field string
	Code  string
}

type ValidationError struct {
	Fields []FieldProblem
}

func (e *ValidationError) Error() string {
	return "accounts: invalid input"
}

type SignInLockedError struct {
	RetryAfter time.Duration
}

func (e *SignInLockedError) Error() string {
	return "accounts: sign in locked"
}
