package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	minPasswordRunes   = 12
	maxPasswordRunes   = 128
	passwordHashLimit  = 4
	pbkdf2Iterations   = 600000
	saltBytes          = 16
	keyBytes           = 32
	pbkdf2SchemeName   = "pbkdf2-sha256"
	passwordHashFields = 4
	passwordHashSep    = "$"
)

var errMalformedPasswordHash = errors.New("malformed password hash")

const dummyPasswordHash = "pbkdf2-sha256$600000$o7h0JR7QcjIrWmIOe8D2Ug$6U9legvP69H2nH+OmgpngK5kndW1DN5T6vN+4sngUG4" //nolint:gosec // hash of a random password that no account holds; spends the same hashing time on an unknown email

func checkPassword(raw string) error {
	runes := utf8.RuneCountInString(raw)
	if runes < minPasswordRunes {
		return &FieldError{Field: "password", Reason: fmt.Sprintf("must be at least %d characters", minPasswordRunes)}
	}
	if runes > maxPasswordRunes {
		return &FieldError{Field: "password", Reason: fmt.Sprintf("must be at most %d characters", maxPasswordRunes)}
	}
	return nil
}

func derivePasswordKey(password string, salt []byte, iterations int) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyBytes)
	if err != nil {
		return nil, fmt.Errorf("derive password key: %w", err)
	}
	return key, nil
}

func encodePasswordHash(iterations int, salt, key []byte) string {
	fields := []string{
		pbkdf2SchemeName,
		strconv.Itoa(iterations),
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	}
	return strings.Join(fields, passwordHashSep)
}

func parsePasswordHash(encoded string) (iterations int, salt, key []byte, err error) {
	fields := strings.Split(encoded, passwordHashSep)
	if len(fields) != passwordHashFields || fields[0] != pbkdf2SchemeName {
		return 0, nil, nil, errMalformedPasswordHash
	}
	iterations, err = strconv.Atoi(fields[1])
	if err != nil {
		return 0, nil, nil, fmt.Errorf("%w: iterations: %w", errMalformedPasswordHash, err)
	}
	salt, err = base64.RawStdEncoding.DecodeString(fields[2])
	if err != nil || len(salt) != saltBytes {
		return 0, nil, nil, fmt.Errorf("%w: salt", errMalformedPasswordHash)
	}
	key, err = base64.RawStdEncoding.DecodeString(fields[3])
	if err != nil || len(key) != keyBytes {
		return 0, nil, nil, fmt.Errorf("%w: key", errMalformedPasswordHash)
	}
	return iterations, salt, key, nil
}

func verifyPassword(encoded, password string) (bool, error) {
	iterations, salt, key, err := parsePasswordHash(encoded)
	if err != nil {
		return false, err
	}
	derived, err := derivePasswordKey(password, salt, iterations)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(derived, key) == 1, nil
}

type hashLimiter struct {
	slots chan struct{}
}

func newHashLimiter(n int) *hashLimiter {
	return &hashLimiter{slots: make(chan struct{}, n)}
}

func (l *hashLimiter) acquire(ctx context.Context) error {
	select {
	case l.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (l *hashLimiter) release() {
	<-l.slots
}
