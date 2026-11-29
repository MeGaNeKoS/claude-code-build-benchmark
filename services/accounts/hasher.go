package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
)

const (
	passwordHashScheme = "pbkdf2-sha256"
	pbkdf2Iterations   = 600000
	saltBytes          = 16
	keyBytes           = 32
)

type PasswordHash string

type passwordHasher struct {
	slots  chan struct{}
	random io.Reader
}

func newPasswordHasher(random io.Reader, maxConcurrent int) *passwordHasher {
	return &passwordHasher{slots: make(chan struct{}, maxConcurrent), random: random}
}

func (h *passwordHasher) hash(ctx context.Context, password Password) (PasswordHash, error) {
	select {
	case h.slots <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err()
	}
	defer func() { <-h.slots }()

	salt := make([]byte, saltBytes)
	if _, err := io.ReadFull(h.random, salt); err != nil {
		return "", fmt.Errorf("read password salt: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, password.value, salt, pbkdf2Iterations, keyBytes)
	if err != nil {
		return "", fmt.Errorf("derive password key: %w", err)
	}
	return encodePasswordHash(salt, key), nil
}

func encodePasswordHash(salt, key []byte) PasswordHash {
	encoding := base64.RawURLEncoding
	return PasswordHash(fmt.Sprintf("%s$%d$%s$%s",
		passwordHashScheme, pbkdf2Iterations, encoding.EncodeToString(salt), encoding.EncodeToString(key)))
}
