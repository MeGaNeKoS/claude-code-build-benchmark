package accounts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

type Clock interface {
	Now() time.Time
}

type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
	FindCredentials(ctx context.Context, email Email) (Credentials, error)
	CreateSession(ctx context.Context, session NewSession) error
	FindSession(ctx context.Context, tokenHash TokenHash) (Session, error)
	DeleteSession(ctx context.Context, tokenHash TokenHash) error
}

type Service struct {
	store  Store
	hasher *PasswordHasher
	clock  Clock
	random io.Reader
}

func NewService(store Store, hasher *PasswordHasher, clock Clock, random io.Reader) *Service {
	return &Service{store: store, hasher: hasher, clock: clock, random: random}
}

type SignUpRequest struct {
	Email    string
	Password string
}

func (s *Service) SignUp(ctx context.Context, request SignUpRequest) (Account, error) {
	email, err := ParseEmail(request.Email)
	if err != nil {
		return Account{}, err
	}
	password, err := NewPassword(request.Password)
	if err != nil {
		return Account{}, err
	}
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return Account{}, fmt.Errorf("hash password: %w", err)
	}
	return s.store.CreateAccount(ctx, NewAccount{
		Email:        email,
		PasswordHash: hash,
		Role:         RolePerson,
		CreatedAt:    s.clock.Now(),
	})
}

type SignInRequest struct {
	Email    string
	Password string
}

type SignedIn struct {
	Token     Token
	ExpiresAt time.Time
}

func (s *Service) SignIn(ctx context.Context, request SignInRequest) (SignedIn, error) {
	email, password, err := parseCredentials(request)
	if err != nil {
		return SignedIn{}, err
	}
	accountID, err := s.verifyCredentials(ctx, email, password)
	if err != nil {
		return SignedIn{}, err
	}
	return s.startSession(ctx, accountID)
}

func parseCredentials(request SignInRequest) (Email, Password, error) {
	email, err := ParseEmail(request.Email)
	if err != nil {
		return "", Password{}, ErrInvalidCredentials
	}
	password, err := NewPassword(request.Password)
	if err != nil {
		return "", Password{}, ErrInvalidCredentials
	}
	return email, password, nil
}

func (s *Service) verifyCredentials(ctx context.Context, email Email, password Password) (AccountID, error) {
	credentials, err := s.store.FindCredentials(ctx, email)
	if errors.Is(err, ErrAccountNotFound) {
		if _, err := s.hasher.Verify(ctx, password, decoyPasswordHash); err != nil {
			return 0, fmt.Errorf("verify against decoy hash: %w", err)
		}
		return 0, ErrInvalidCredentials
	}
	if err != nil {
		return 0, fmt.Errorf("find credentials: %w", err)
	}
	matches, err := s.hasher.Verify(ctx, password, credentials.PasswordHash)
	if err != nil {
		return 0, fmt.Errorf("verify password: %w", err)
	}
	if !matches {
		return 0, ErrInvalidCredentials
	}
	return credentials.AccountID, nil
}

func (s *Service) startSession(ctx context.Context, accountID AccountID) (SignedIn, error) {
	token, err := newToken(s.random)
	if err != nil {
		return SignedIn{}, err
	}
	signedInAt := s.clock.Now()
	expiresAt := sessionExpiry(signedInAt)
	err = s.store.CreateSession(ctx, NewSession{
		TokenHash: hashToken(token),
		AccountID: accountID,
		CreatedAt: signedInAt,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return SignedIn{}, fmt.Errorf("create session: %w", err)
	}
	return SignedIn{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) Authenticate(ctx context.Context, token Token) (Account, error) {
	session, err := s.store.FindSession(ctx, hashToken(token))
	if errors.Is(err, ErrSessionNotFound) {
		return Account{}, ErrUnauthenticated
	}
	if err != nil {
		return Account{}, fmt.Errorf("find session: %w", err)
	}
	if sessionExpired(session, s.clock.Now()) {
		return Account{}, ErrUnauthenticated
	}
	return session.Account, nil
}

func (s *Service) SignOut(ctx context.Context, token Token) error {
	if err := s.store.DeleteSession(ctx, hashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
