package accounts

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"time"
)

const (
	tokenSize       = 32
	sessionDuration = 24 * time.Hour
)

var (
	ErrCredentials = errors.New("Incorrect email or password.")
	ErrSession     = errors.New("Provide a valid bearer token.")
)

type Digest [sha256.Size]byte

type Session struct {
	Digest    Digest
	AccountID int64
	Expires   time.Time
}

type SessionStore interface {
	Prune(context.Context, Cutoffs) error
	Account(context.Context, Email) (*Record, error)
	Failures(context.Context, Email, time.Time) (Failures, error)
	RecordFailure(context.Context, Email, Cutoffs) error
	Save(context.Context, Session, Cutoffs) error
	Lookup(context.Context, Digest, time.Time) (Principal, error)
	Revoke(context.Context, Digest) error
}

func (s *Service) Login(ctx context.Context, raw, password string) (string, error) {
	email, err := canonical(raw)
	if err != nil {
		return "", err
	}
	unlock, err := s.attempts.lock(ctx, email)
	if err != nil {
		return "", err
	}
	defer unlock()
	now := s.now()
	failures, err := s.store.Failures(ctx, email, now.Add(-window))
	if err != nil {
		return "", err
	}
	if err := failures.check(now); err != nil {
		return "", err
	}
	user, err := s.store.Account(ctx, email)
	if err != nil {
		return "", err
	}
	hash := Hash{Salt: make([]byte, saltBytes), Iterations: iterations, Digest: make([]byte, sha256.Size)}
	if user != nil {
		hash = user.Password
	}
	valid, err := s.matches(ctx, hash, password)
	if err != nil {
		return "", err
	}
	if user == nil || !valid {
		if err := s.store.RecordFailure(ctx, email, cutoffs(s.now())); err != nil {
			return "", err
		}
		return "", ErrCredentials
	}
	return s.issue(ctx, user.ID)
}

func (s *Service) issue(ctx context.Context, id int64) (string, error) {
	raw := make([]byte, tokenSize)
	if _, err := io.ReadFull(s.random, raw); err != nil {
		return "", err
	}
	now := s.now()
	session := Session{Digest: sha256.Sum256(raw), AccountID: id, Expires: now.Add(sessionDuration)}
	if err := s.store.Save(ctx, session, cutoffs(now)); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func tokenDigest(token string) (Digest, error) {
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != tokenSize {
		return Digest{}, ErrSession
	}
	return sha256.Sum256(raw), nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (Principal, error) {
	digest, err := tokenDigest(token)
	if err != nil {
		return Principal{}, err
	}
	return s.store.Lookup(ctx, digest, s.now())
}

func (s *Service) Logout(ctx context.Context, token string) error {
	digest, err := tokenDigest(token)
	if err != nil {
		return err
	}
	if _, err = s.store.Lookup(ctx, digest, s.now()); err != nil {
		return err
	}
	return s.store.Revoke(ctx, digest)
}
