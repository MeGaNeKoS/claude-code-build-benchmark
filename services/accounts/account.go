package accounts

import (
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

type AccountID int64

type Email string

type Role string

const (
	RolePerson Role = "person"
	RoleAdmin  Role = "admin"
)

const maxEmailBytes = 254

type Account struct {
	ID        AccountID
	Email     Email
	Role      Role
	CreatedAt time.Time
}

type NewAccount struct {
	Email        Email
	PasswordHash PasswordHash
	Role         Role
	CreatedAt    time.Time
}

func ParseEmail(raw string) (Email, error) {
	if len(raw) > maxEmailBytes {
		return "", ErrInvalidEmail
	}
	parsed, err := mail.ParseAddress(raw)
	if err != nil {
		return "", ErrInvalidEmail
	}
	if parsed.Name != "" || parsed.Address != raw {
		return "", ErrInvalidEmail
	}
	if !isPlainASCIIAddress(raw) {
		return "", ErrInvalidEmail
	}
	return Email(strings.ToLower(raw)), nil
}

func isPlainASCIIAddress(raw string) bool {
	if strings.Contains(raw, "[") {
		return false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}
