package accounts

import (
	"encoding/base32"
	"io"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	emailMaxRunes    = 254
	passwordMinRunes = 12
	passwordMaxRunes = 128
	accountIDBytes   = 16
)

var accountIDEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

type AccountID string

type Email string

type Role string

const (
	RoleMember Role = "member"
	RoleAdmin  Role = "admin"
)

type Account struct {
	ID           AccountID
	Email        Email
	Role         Role
	PasswordHash PasswordHash
	CreatedAt    time.Time
}

type Caller struct {
	ID    AccountID
	Email Email
	Role  Role
}

func ParseEmail(text string) (Email, error) {
	normalized := strings.ToLower(strings.TrimSpace(text))
	if !isBareAddress(normalized) || utf8.RuneCountInString(normalized) > emailMaxRunes {
		return "", ErrInvalidEmail
	}
	return Email(normalized), nil
}

func isBareAddress(text string) bool {
	address, err := mail.ParseAddress(text)
	return err == nil && address.Name == "" && address.Address == text
}

func checkPasswordLength(password string) *FieldProblem {
	runes := utf8.RuneCountInString(password)
	if runes < passwordMinRunes || runes > passwordMaxRunes {
		return &FieldProblem{Field: FieldPassword, Code: codePasswordLength}
	}
	return nil
}

func checkSignUpFields(emailText, password string) (Email, []FieldProblem) {
	email, emailErr := ParseEmail(emailText)
	var problems []FieldProblem
	if emailErr != nil {
		problems = append(problems, FieldProblem{Field: FieldEmail, Code: codeInvalidEmail})
	}
	if problem := checkPasswordLength(password); problem != nil {
		problems = append(problems, *problem)
	}
	return email, problems
}

func newAccountID(random io.Reader) (AccountID, error) {
	raw := make([]byte, accountIDBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", err
	}
	return AccountID(accountIDEncoding.EncodeToString(raw)), nil
}
