package accounts

import (
	"context"
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"errors"
	"io"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	minPassword = 12
	maxPassword = 128
	maxEmail    = 254
	saltBytes   = 16
	iterations  = 600000
)

var (
	ErrEmail    = errors.New("Provide an ASCII email address with a domain, up to 254 bytes.")
	ErrPassword = errors.New("Password must contain 12 to 128 characters.")
)

type Hash struct {
	Salt, Digest []byte
	Iterations   int
}

func validate(email, password string) (Email, error) {
	if n := utf8.RuneCountInString(password); n < minPassword || n > maxPassword || !utf8.ValidString(password) {
		return "", ErrPassword
	}
	return canonical(email)
}

func canonical(raw string) (Email, error) {
	for _, r := range raw {
		if r > unicode.MaxASCII || unicode.IsControl(r) {
			return "", ErrEmail
		}
	}
	address := strings.ToLower(strings.TrimSpace(raw))
	if len(address) > maxEmail {
		return "", ErrEmail
	}
	parsed, err := mail.ParseAddress(address)
	if err != nil || parsed.Name != "" || parsed.Address != address {
		return "", ErrEmail
	}
	return Email(address), nil
}

func (s *Service) hash(ctx context.Context, password string) (Hash, error) {
	hash := Hash{Salt: make([]byte, saltBytes), Iterations: iterations}
	if _, err := io.ReadFull(s.random, hash.Salt); err != nil {
		return Hash{}, err
	}
	digest, err := s.derive(ctx, hash, password)
	hash.Digest = digest
	return hash, err
}

func (s *Service) matches(ctx context.Context, hash Hash, password string) (bool, error) {
	digest, err := s.derive(ctx, hash, password)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare(hash.Digest, digest) == 1, nil
}

func (s *Service) derive(ctx context.Context, hash Hash, password string) ([]byte, error) {
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return pbkdf2.Key(sha256.New, password, hash.Salt, hash.Iterations, sha256.Size)
}
