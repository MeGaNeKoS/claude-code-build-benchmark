package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"unicode/utf8"
)

const (
	minPasswordRunes = 12
	maxPasswordRunes = 128
	pbkdf2Iterations = 600000
	saltBytes        = 16
	keyBytes         = 32
	hashScheme       = "pbkdf2-sha256"
)

type Password struct {
	value string
}

type PasswordHash string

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
	select {
	case h.slots <- struct{}{}:
	case <-ctx.Done():
		return "", fmt.Errorf("wait for a password hash slot: %w", ctx.Err())
	}
	defer func() { <-h.slots }()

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
