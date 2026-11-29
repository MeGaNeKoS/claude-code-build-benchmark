package scheduling

import (
	"errors"
	"strings"
)

var (
	ErrForbidden     = errors.New("forbidden")
	ErrRoomNotFound  = errors.New("room not found")
	ErrRoomNameTaken = errors.New("room name taken")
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
