package accounts

import (
	"errors"
	"strings"
)

var (
	ErrEmailTaken         = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthenticated    = errors.New("unauthenticated")
	ErrAccountNotFound    = errors.New("account not found")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSignInLocked       = errors.New("sign in locked")
)

type FieldProblem struct {
	Field  string
	Reason string
}

func (p FieldProblem) Error() string {
	return p.Field + ": " + p.Reason
}

type InvalidInputError struct {
	Problems []FieldProblem
}

func (e *InvalidInputError) Error() string {
	fields := make([]string, 0, len(e.Problems))
	for _, problem := range e.Problems {
		fields = append(fields, problem.Field)
	}
	return "invalid input in " + strings.Join(fields, ", ")
}
