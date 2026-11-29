package accounts

import (
	"fmt"
	"net/mail"
	"strings"
)

const maxEmailBytes = 254

type Email string

func ParseEmail(raw string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	if normalized == "" {
		return "", &FieldError{Field: "email", Reason: "must not be empty"}
	}
	if len(normalized) > maxEmailBytes {
		return "", &FieldError{Field: "email", Reason: fmt.Sprintf("must be at most %d bytes", maxEmailBytes)}
	}
	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Name != "" || address.Address != normalized {
		return "", &FieldError{Field: "email", Reason: "must be a single bare address"}
	}
	return Email(normalized), nil
}
