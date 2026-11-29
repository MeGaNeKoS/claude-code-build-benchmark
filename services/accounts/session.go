package accounts

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"time"
)

const (
	sessionLifetime = 24 * time.Hour
	tokenBytes      = 32
	tokenDigestSize = sha256.Size
)

var (
	ErrInvalidCredentials = errors.New("the email or password is wrong")
	ErrUnauthenticated    = errors.New("the token is unknown, expired, or signed out")
	ErrUserNotFound       = errors.New("no user has this email")
	ErrSessionNotFound    = errors.New("no session has this token")
)

type Caller struct {
	ID    UserID
	Email Email
	Role  Role
}

type Session struct {
	Token     string
	ExpiresAt time.Time
}

type StoredUser struct {
	Account      Account
	PasswordHash string
}

type NewSession struct {
	UserID    UserID
	TokenHash [tokenDigestSize]byte
	CreatedAt time.Time
	ExpiresAt time.Time
}

type SessionOwner struct {
	Caller    Caller
	ExpiresAt time.Time
}

func (s *Service) SignIn(ctx context.Context, rawEmail, rawPassword string) (Session, error) {
	now := s.clock()
	key := signInKey(rawEmail)
	failures, err := s.store.RecentSignInFailures(ctx, key, now.Add(-ThrottleWindow))
	if err != nil {
		return Session{}, err
	}
	if err := checkThrottle(failures, now); err != nil {
		return Session{}, err
	}
	user, err := s.authenticateUser(ctx, rawEmail, rawPassword)
	if errors.Is(err, ErrInvalidCredentials) {
		if recordErr := s.store.RecordSignInFailure(ctx, key, now); recordErr != nil {
			return Session{}, recordErr
		}
		return Session{}, ErrInvalidCredentials
	}
	if err != nil {
		return Session{}, err
	}
	if err := s.store.ClearSignInFailures(ctx, key); err != nil {
		return Session{}, err
	}
	if err := s.store.DeleteExpiredSessions(ctx, user.Account.ID, now); err != nil {
		return Session{}, err
	}
	return s.openSession(ctx, user.Account.ID, now)
}

func (s *Service) authenticateUser(ctx context.Context, rawEmail, rawPassword string) (StoredUser, error) {
	email, err := ParseEmail(rawEmail)
	if err != nil {
		return StoredUser{}, s.refuseSignIn(ctx, rawPassword)
	}
	user, err := s.store.FindUserByEmail(ctx, email)
	if errors.Is(err, ErrUserNotFound) {
		return StoredUser{}, s.refuseSignIn(ctx, rawPassword)
	}
	if err != nil {
		return StoredUser{}, err
	}
	matches, err := s.verify(ctx, user.PasswordHash, rawPassword)
	if err != nil {
		return StoredUser{}, err
	}
	if !matches {
		return StoredUser{}, ErrInvalidCredentials
	}
	return user, nil
}

func (s *Service) refuseSignIn(ctx context.Context, rawPassword string) error {
	if _, err := s.verify(ctx, dummyPasswordHash, rawPassword); err != nil {
		return err
	}
	return ErrInvalidCredentials
}

func (s *Service) openSession(ctx context.Context, userID UserID, now time.Time) (Session, error) {
	token, digest, err := newToken(s.random)
	if err != nil {
		return Session{}, err
	}
	expiresAt := now.Add(sessionLifetime)
	err = s.store.CreateSession(ctx, NewSession{UserID: userID, TokenHash: digest, CreatedAt: now, ExpiresAt: expiresAt})
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) verify(ctx context.Context, encoded, rawPassword string) (bool, error) {
	if err := s.limiter.acquire(ctx); err != nil {
		return false, err
	}
	defer s.limiter.release()
	return verifyPassword(encoded, rawPassword)
}

func (s *Service) Authenticate(ctx context.Context, token string) (Caller, error) {
	if token == "" {
		return Caller{}, ErrUnauthenticated
	}
	owner, err := s.store.FindSession(ctx, hashToken(token))
	if errors.Is(err, ErrSessionNotFound) {
		return Caller{}, ErrUnauthenticated
	}
	if err != nil {
		return Caller{}, err
	}
	if !owner.ExpiresAt.After(s.clock()) {
		return Caller{}, ErrUnauthenticated
	}
	return owner.Caller, nil
}

func (s *Service) SignOut(ctx context.Context, token string) error {
	return s.store.DeleteSession(ctx, hashToken(token))
}

func newToken(random io.Reader) (string, [tokenDigestSize]byte, error) {
	raw := make([]byte, tokenBytes)
	if _, err := io.ReadFull(random, raw); err != nil {
		return "", [tokenDigestSize]byte{}, fmt.Errorf("read token bytes: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) [tokenDigestSize]byte {
	return sha256.Sum256([]byte(token))
}
