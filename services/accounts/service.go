package accounts

import (
	"context"
	"fmt"
	"io"
	"time"
)

type NewUser struct {
	Email        Email
	PasswordHash string
	Role         Role
	CreatedAt    time.Time
}

type Store interface {
	CreateUser(ctx context.Context, user NewUser) (Account, error)
	FindUserByEmail(ctx context.Context, email Email) (StoredUser, error)
	CreateSession(ctx context.Context, session NewSession) error
	DeleteExpiredSessions(ctx context.Context, userID UserID, now time.Time) error
	FindSession(ctx context.Context, tokenHash [tokenDigestSize]byte) (SessionOwner, error)
	DeleteSession(ctx context.Context, tokenHash [tokenDigestSize]byte) error
	RecentSignInFailures(ctx context.Context, key string, since time.Time) ([]time.Time, error)
	RecordSignInFailure(ctx context.Context, key string, at time.Time) error
	ClearSignInFailures(ctx context.Context, key string) error
	EnsureSoleAdmin(ctx context.Context, email Email, passwordHash string, now time.Time) error
	EmailsOf(ctx context.Context, ids []UserID) (map[UserID]Email, error)
}

type Service struct {
	store   Store
	clock   func() time.Time
	random  io.Reader
	limiter *hashLimiter
}

func NewService(store Store, clock func() time.Time, random io.Reader) *Service {
	return &Service{store: store, clock: clock, random: random, limiter: newHashLimiter(passwordHashLimit)}
}

func (s *Service) EmailsOf(ctx context.Context, ids []UserID) (map[UserID]Email, error) {
	return s.store.EmailsOf(ctx, ids)
}

func (s *Service) SignUp(ctx context.Context, rawEmail, rawPassword string) (Account, error) {
	email, err := parseCredentials(rawEmail, rawPassword)
	if err != nil {
		return Account{}, err
	}
	hash, err := s.hashPassword(ctx, rawPassword)
	if err != nil {
		return Account{}, err
	}
	return s.store.CreateUser(ctx, NewUser{
		Email:        email,
		PasswordHash: hash,
		Role:         RoleMember,
		CreatedAt:    s.clock(),
	})
}

func parseCredentials(rawEmail, rawPassword string) (Email, error) {
	email, emailErr := ParseEmail(rawEmail)
	passwordErr := checkPassword(rawPassword)
	if err := validationErrorFrom(emailErr, passwordErr); err != nil {
		return "", err
	}
	return email, nil
}

func (s *Service) hashPassword(ctx context.Context, password string) (string, error) {
	if err := s.limiter.acquire(ctx); err != nil {
		return "", err
	}
	defer s.limiter.release()
	salt := make([]byte, saltBytes)
	if _, err := io.ReadFull(s.random, salt); err != nil {
		return "", fmt.Errorf("read password salt: %w", err)
	}
	key, err := derivePasswordKey(password, salt, pbkdf2Iterations)
	if err != nil {
		return "", err
	}
	return encodePasswordHash(pbkdf2Iterations, salt, key), nil
}
