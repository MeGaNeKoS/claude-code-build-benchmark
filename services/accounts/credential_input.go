package accounts

import (
	"net/mail"
	"strings"
	"unicode/utf8"
)

const (
	minPasswordRunes = 12
	maxPasswordRunes = 128
	maxEmailBytes    = 254
)

type Email string

type Password string

type Credentials struct {
	email    Email
	password Password
}

func NewCredentials(email, password string) (Credentials, error) {
	address, emailErr := ParseEmail(email)
	fields := make([]FieldError, 0, 2)
	if emailErr != nil {
		fields = append(fields, *emailErr)
	}
	if !validPassword(Password(password)) {
		fields = append(fields, FieldError{Field: "password", Code: "length", Detail: "Use 12 through 128 characters."})
	}
	if len(fields) > 0 {
		return Credentials{}, &ValidationError{Fields: fields}
	}
	return Credentials{email: address, password: Password(password)}, nil
}

func NewSignInCredentials(email, password string) (Credentials, error) {
	address, emailErr := ParseEmail(email)
	if emailErr != nil {
		return Credentials{}, &ValidationError{Fields: []FieldError{*emailErr}}
	}
	return Credentials{email: address, password: Password(password)}, nil
}

func validPassword(password Password) bool {
	count := utf8.RuneCountInString(string(password))
	return utf8.ValidString(string(password)) && count >= minPasswordRunes && count <= maxPasswordRunes
}

func ParseEmail(raw string) (Email, *FieldError) {
	normalized := strings.ToLower(strings.TrimSpace(raw))
	address, err := mail.ParseAddress(normalized)
	if err != nil || address.Address != normalized || len(normalized) > maxEmailBytes {
		return "", &FieldError{Field: "email", Code: "invalid_email", Detail: "Enter a valid email address."}
	}
	return Email(normalized), nil
}
