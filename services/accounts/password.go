package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	ProductionHashIterations = 600_000
	passwordHashAlgorithm    = "pbkdf2-sha256"
	passwordHashSeparator    = "$"
	passwordHashFieldCount   = 4
	passwordSaltBytes        = 16
	passwordKeyBytes         = 32
	hashSlotWaitLimit        = 10 * time.Second
	absentAccountPassword    = "absent account placeholder"
)

type PasswordHash string

type storedPasswordHash struct {
	iterations int
	salt       []byte
	key        []byte
}

func (s *Service) hashPassword(ctx context.Context, password string) (PasswordHash, error) {
	if err := s.acquireHashSlot(ctx); err != nil {
		return "", err
	}
	defer s.releaseHashSlot()
	s.onHashStart()
	return s.newPasswordHash(password)
}

func (s *Service) verifyPassword(ctx context.Context, stored PasswordHash, password string) (bool, error) {
	if err := s.acquireHashSlot(ctx); err != nil {
		return false, err
	}
	defer s.releaseHashSlot()
	s.onHashStart()
	parsed, err := parsePasswordHash(stored)
	if err != nil {
		return false, err
	}
	key, err := derivePasswordKey(password, parsed.salt, parsed.iterations, len(parsed.key))
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(key, parsed.key) == 1, nil
}

func (s *Service) newPasswordHash(password string) (PasswordHash, error) {
	salt, err := newPasswordSalt(s.random)
	if err != nil {
		return "", err
	}
	key, err := derivePasswordKey(password, salt, s.hashIterations, passwordKeyBytes)
	if err != nil {
		return "", err
	}
	return formatPasswordHash(s.hashIterations, salt, key), nil
}

func (s *Service) acquireHashSlot(ctx context.Context) error {
	waitCtx, cancel := context.WithTimeout(ctx, hashSlotWaitLimit)
	defer cancel()
	select {
	case s.slots <- struct{}{}:
		return nil
	case <-waitCtx.Done():
		return ErrBusy
	}
}

func (s *Service) releaseHashSlot() {
	<-s.slots
}

func newPasswordSalt(random io.Reader) ([]byte, error) {
	salt := make([]byte, passwordSaltBytes)
	if _, err := io.ReadFull(random, salt); err != nil {
		return nil, err
	}
	return salt, nil
}

func derivePasswordKey(password string, salt []byte, iterations, keyBytes int) ([]byte, error) {
	return pbkdf2.Key(sha256.New, password, salt, iterations, keyBytes)
}

func formatPasswordHash(iterations int, salt, key []byte) PasswordHash {
	fields := []string{
		passwordHashAlgorithm,
		strconv.Itoa(iterations),
		base64.RawURLEncoding.EncodeToString(salt),
		base64.RawURLEncoding.EncodeToString(key),
	}
	return PasswordHash(strings.Join(fields, passwordHashSeparator))
}

func parsePasswordHash(stored PasswordHash) (storedPasswordHash, error) {
	fields := strings.Split(string(stored), passwordHashSeparator)
	if len(fields) != passwordHashFieldCount || fields[0] != passwordHashAlgorithm {
		return storedPasswordHash{}, errMalformedPasswordHash
	}
	iterations, err := strconv.Atoi(fields[1])
	if err != nil || iterations < 1 {
		return storedPasswordHash{}, errMalformedPasswordHash
	}
	salt, err := base64.RawURLEncoding.DecodeString(fields[2])
	if err != nil || len(salt) != passwordSaltBytes {
		return storedPasswordHash{}, errMalformedPasswordHash
	}
	key, err := base64.RawURLEncoding.DecodeString(fields[3])
	if err != nil || len(key) != passwordKeyBytes {
		return storedPasswordHash{}, errMalformedPasswordHash
	}
	return storedPasswordHash{iterations: iterations, salt: salt, key: key}, nil
}
