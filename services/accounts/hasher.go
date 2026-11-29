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
)

const (
	passwordHashScheme = "pbkdf2-sha256"
	pbkdf2Iterations   = 600000
	saltBytes          = 16
	keyBytes           = 32
	hashFieldCount     = 4

	dummyPasswordHash PasswordHash = "pbkdf2-sha256$600000$lQCHE0By_3lw_rMNUUB6Ng$BdSJ9_MQZxsvkhqg52d8IkJNQiON9J-_Z3mwQsKFaPY"
)

var errMalformedPasswordHash = errors.New("stored password hash is malformed")

type PasswordHash string

type passwordHasher struct {
	slots  chan struct{}
	random io.Reader
}

func newPasswordHasher(random io.Reader, maxConcurrent int) *passwordHasher {
	return &passwordHasher{slots: make(chan struct{}, maxConcurrent), random: random}
}

func (h *passwordHasher) acquire(ctx context.Context) error {
	select {
	case h.slots <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *passwordHasher) release() {
	<-h.slots
}

func (h *passwordHasher) hash(ctx context.Context, password Password) (PasswordHash, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()

	salt := make([]byte, saltBytes)
	if _, err := io.ReadFull(h.random, salt); err != nil {
		return "", fmt.Errorf("read password salt: %w", err)
	}
	key, err := derive(password.value, salt, pbkdf2Iterations, keyBytes)
	if err != nil {
		return "", err
	}
	return encodePasswordHash(salt, key), nil
}

func (h *passwordHasher) verify(ctx context.Context, password string, stored PasswordHash) (bool, error) {
	salt, key, iterations, err := decodePasswordHash(stored)
	if err != nil {
		return false, err
	}
	if err := h.acquire(ctx); err != nil {
		return false, err
	}
	defer h.release()

	derived, err := derive(password, salt, iterations, len(key))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(derived, key) == 1, nil
}

func derive(password string, salt []byte, iterations, keyLength int) ([]byte, error) {
	key, err := pbkdf2.Key(sha256.New, password, salt, iterations, keyLength)
	if err != nil {
		return nil, fmt.Errorf("derive password key: %w", err)
	}
	return key, nil
}

func encodePasswordHash(salt, key []byte) PasswordHash {
	encoding := base64.RawURLEncoding
	return PasswordHash(fmt.Sprintf("%s$%d$%s$%s",
		passwordHashScheme, pbkdf2Iterations, encoding.EncodeToString(salt), encoding.EncodeToString(key)))
}

func decodePasswordHash(stored PasswordHash) (salt, key []byte, iterations int, err error) {
	fields := strings.Split(string(stored), "$")
	if len(fields) != hashFieldCount || fields[0] != passwordHashScheme {
		return nil, nil, 0, errMalformedPasswordHash
	}
	iterations, err = strconv.Atoi(fields[1])
	if err != nil || iterations <= 0 {
		return nil, nil, 0, errMalformedPasswordHash
	}
	encoding := base64.RawURLEncoding
	salt, err = encoding.DecodeString(fields[2])
	if err != nil || len(salt) != saltBytes {
		return nil, nil, 0, errMalformedPasswordHash
	}
	key, err = encoding.DecodeString(fields[3])
	if err != nil || len(key) != keyBytes {
		return nil, nil, 0, errMalformedPasswordHash
	}
	return salt, key, iterations, nil
}
