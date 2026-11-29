package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	minPasswordRunes = 12
	maxPasswordRunes = 128
	pbkdf2Iterations = 600000
	saltBytes        = 16
	keyBytes         = 32
	hashScheme       = "pbkdf2-sha256"
	hashFieldCount   = 4
)

const decoyPasswordHash PasswordHash = "pbkdf2-sha256$600000$EpxI_HL8yI9kq9MhudHaOw$RaS58TAat6WF0_lVl3LfkhbB3xYGSZAB-t598Clu5FQ"

type Password struct {
	value string
}

type PasswordHash string

type Credentials struct {
	AccountID    AccountID
	PasswordHash PasswordHash
}

func NewPassword(raw string) (Password, error) {
	runeCount := utf8.RuneCountInString(raw)
	if runeCount < minPasswordRunes || runeCount > maxPasswordRunes {
		return Password{}, ErrPasswordLength
	}
	return Password{value: raw}, nil
}

type PasswordHasher struct {
	slots  chan struct{}
	random io.Reader
}

func NewPasswordHasher(maxConcurrent int, random io.Reader) *PasswordHasher {
	return &PasswordHasher{
		slots:  make(chan struct{}, maxConcurrent),
		random: random,
	}
}

func (h *PasswordHasher) Hash(ctx context.Context, password Password) (PasswordHash, error) {
	release, err := h.acquireSlot(ctx)
	if err != nil {
		return "", err
	}
	defer release()

	salt := make([]byte, saltBytes)
	if _, err := io.ReadFull(h.random, salt); err != nil {
		return "", fmt.Errorf("read password salt: %w", err)
	}
	key, err := deriveKey(password, salt)
	if err != nil {
		return "", err
	}
	return encodeHash(salt, key), nil
}

func (h *PasswordHasher) Verify(ctx context.Context, password Password, stored PasswordHash) (bool, error) {
	salt, expectedKey, err := decodeHash(stored)
	if err != nil {
		return false, err
	}
	release, err := h.acquireSlot(ctx)
	if err != nil {
		return false, err
	}
	defer release()

	key, err := deriveKey(password, salt)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(key, expectedKey) == 1, nil
}

func (h *PasswordHasher) acquireSlot(ctx context.Context) (func(), error) {
	select {
	case h.slots <- struct{}{}:
		return func() { <-h.slots }, nil
	case <-ctx.Done():
		return nil, fmt.Errorf("wait for a password hash slot: %w", ctx.Err())
	}
}

func deriveKey(password Password, salt []byte) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, password.value, salt, pbkdf2Iterations, keyBytes)
	if err != nil {
		return nil, fmt.Errorf("derive password key: %w", err)
	}
	return key, nil
}

func encodeHash(salt, key []byte) PasswordHash {
	return PasswordHash(fmt.Sprintf("%s$%d$%s$%s",
		hashScheme,
		pbkdf2Iterations,
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(key),
	))
}

func decodeHash(stored PasswordHash) (salt, key []byte, err error) {
	fields := strings.Split(string(stored), "$")
	if len(fields) != hashFieldCount || fields[0] != hashScheme || fields[1] != strconv.Itoa(pbkdf2Iterations) {
		return nil, nil, errors.New("stored password hash has an unknown format")
	}
	salt, err = base64.RawURLEncoding.DecodeString(fields[2])
	if err != nil {
		return nil, nil, fmt.Errorf("decode password salt: %w", err)
	}
	key, err = base64.RawURLEncoding.DecodeString(fields[3])
	if err != nil {
		return nil, nil, fmt.Errorf("decode password key: %w", err)
	}
	if len(key) != keyBytes {
		return nil, nil, fmt.Errorf("stored password key has %d bytes, want %d", len(key), keyBytes)
	}
	return salt, key, nil
}
