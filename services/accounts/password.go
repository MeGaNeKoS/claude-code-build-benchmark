package accounts

import (
	"log/slog"
	"unicode/utf8"
)

const (
	minPasswordCharacters = 12
	maxPasswordCharacters = 128
	redactedPassword      = "[redacted]"
)

type Password struct {
	value string
}

func ParsePassword(raw string) (Password, error) {
	characters := utf8.RuneCountInString(raw)
	if characters < minPasswordCharacters || characters > maxPasswordCharacters {
		return Password{}, FieldProblem{Field: "password", Reason: "must be 12 to 128 characters"}
	}
	return Password{value: raw}, nil
}

func (p Password) String() string {
	return redactedPassword
}

func (p Password) LogValue() slog.Value {
	return slog.StringValue(redactedPassword)
}
