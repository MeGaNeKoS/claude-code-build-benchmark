package accounts

import (
	"context"
	"errors"
	"io"
	"time"
)

type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
	FindCredentials(ctx context.Context, email Email) (Credentials, error)
	CreateSession(ctx context.Context, session NewSession) error
	FindSession(ctx context.Context, key SessionKey) (SessionRecord, error)
	DeleteSession(ctx context.Context, key SessionKey) error
}

type Service struct {
	store  Store
	hasher *passwordHasher
	random io.Reader
	now    func() time.Time
}

func NewService(store Store, random io.Reader, now func() time.Time, maxConcurrentHashes int) *Service {
	return &Service{
		store:  store,
		hasher: newPasswordHasher(random, maxConcurrentHashes),
		random: random,
		now:    now,
	}
}

func (s *Service) SignUp(ctx context.Context, input SignUpInput) (Account, error) {
	email, password, err := parseSignUp(input)
	if err != nil {
		return Account{}, err
	}
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return Account{}, err
	}
	return s.store.CreateAccount(ctx, NewAccount{Email: email, PasswordHash: hash, CreatedAt: s.now()})
}

func (s *Service) SignIn(ctx context.Context, input SignInInput) (Session, error) {
	email, err := ParseEmail(input.Email)
	if err != nil {
		return Session{}, ErrInvalidCredentials
	}
	credentials, err := s.store.FindCredentials(ctx, email)
	if errors.Is(err, ErrAccountNotFound) {
		return Session{}, s.rejectUnknownAccount(ctx, input.Password)
	}
	if err != nil {
		return Session{}, err
	}
	matches, err := s.hasher.verify(ctx, input.Password, credentials.PasswordHash)
	if err != nil {
		return Session{}, err
	}
	if !matches {
		return Session{}, ErrInvalidCredentials
	}
	return s.startSession(ctx, credentials.AccountID)
}

func (s *Service) rejectUnknownAccount(ctx context.Context, password string) error {
	if _, err := s.hasher.verify(ctx, password, dummyPasswordHash); err != nil {
		return err
	}
	return ErrInvalidCredentials
}

func (s *Service) startSession(ctx context.Context, accountID AccountID) (Session, error) {
	token, err := newToken(s.random)
	if err != nil {
		return Session{}, err
	}
	now := s.now()
	expiresAt := now.Add(sessionLifetime)
	err = s.store.CreateSession(ctx, NewSession{
		Key:       sessionKeyOf(token.value),
		AccountID: accountID,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) Authenticate(ctx context.Context, rawToken string) (Caller, error) {
	token, ok := parseToken(rawToken)
	if !ok {
		return Caller{}, ErrUnauthenticated
	}
	key := sessionKeyOf(token.value)
	record, err := s.store.FindSession(ctx, key)
	if errors.Is(err, ErrSessionNotFound) {
		return Caller{}, ErrUnauthenticated
	}
	if err != nil {
		return Caller{}, err
	}
	if isExpired(record.ExpiresAt, s.now()) {
		return Caller{}, ErrUnauthenticated
	}
	return Caller{AccountID: record.AccountID, Email: record.Email, Session: key}, nil
}

func (s *Service) SignOut(ctx context.Context, caller Caller) error {
	return s.store.DeleteSession(ctx, caller.Session)
}

func parseSignUp(input SignUpInput) (Email, Password, error) {
	email, emailErr := ParseEmail(input.Email)
	password, passwordErr := ParsePassword(input.Password)
	if invalid := collectProblems(emailErr, passwordErr); invalid != nil {
		return "", Password{}, invalid
	}
	return email, password, nil
}

func collectProblems(errs ...error) *InvalidInputError {
	var problems []FieldProblem
	for _, err := range errs {
		var problem FieldProblem
		if errors.As(err, &problem) {
			problems = append(problems, problem)
		}
	}
	if len(problems) == 0 {
		return nil
	}
	return &InvalidInputError{Problems: problems}
}
