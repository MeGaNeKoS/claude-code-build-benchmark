package accounts

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

const maxEmailCharacters = 254

type Email string

func ParseEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if utf8.RuneCountInString(normalized) > maxEmailCharacters {
		return "", FieldProblem{Field: "email", Reason: "must be at most 254 characters"}
	}
	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Address != normalized || address.Name != "" {
		return "", FieldProblem{Field: "email", Reason: "must be a bare email address"}
	}
	return Email(normalized), nil
}
