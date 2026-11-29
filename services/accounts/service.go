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
	FindEmails(ctx context.Context, ids []AccountID) (map[AccountID]Email, error)
	DeleteSession(ctx context.Context, key SessionKey) error
	RecordSignInAttempt(ctx context.Context, attempt SignInAttempt) (bool, error)
	ClearSignInFailures(ctx context.Context, email Email) error
	DeleteSessionsExpiredBy(ctx context.Context, at time.Time) (int64, error)
	DeleteSignInFailuresBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

type ServiceConfig struct {
	Store               Store
	Random              io.Reader
	Now                 func() time.Time
	MaxConcurrentHashes int
	AdminEmail          Email
}

type Service struct {
	store      Store
	hasher     *passwordHasher
	random     io.Reader
	now        func() time.Time
	adminEmail Email
}

func NewService(config ServiceConfig) *Service {
	return &Service{
		store:      config.Store,
		hasher:     newPasswordHasher(config.Random, config.MaxConcurrentHashes),
		random:     config.Random,
		now:        config.Now,
		adminEmail: config.AdminEmail,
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
	recorded, err := s.store.RecordSignInAttempt(ctx, newSignInAttempt(email, s.now()))
	if err != nil {
		return Session{}, err
	}
	if !recorded {
		return Session{}, ErrSignInLocked
	}
	accountID, err := s.checkCredentials(ctx, email, input.Password)
	if err != nil {
		return Session{}, err
	}
	if err := s.store.ClearSignInFailures(ctx, email); err != nil {
		return Session{}, err
	}
	return s.startSession(ctx, accountID)
}

func (s *Service) checkCredentials(ctx context.Context, email Email, password string) (AccountID, error) {
	credentials, err := s.store.FindCredentials(ctx, email)
	if errors.Is(err, ErrAccountNotFound) {
		return 0, s.rejectUnknownAccount(ctx, password)
	}
	if err != nil {
		return 0, err
	}
	matches, err := s.hasher.verify(ctx, password, credentials.PasswordHash)
	if err != nil {
		return 0, err
	}
	if !matches {
		return 0, ErrInvalidCredentials
	}
	return credentials.AccountID, nil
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
	return Caller{AccountID: record.AccountID, Email: record.Email, Session: key, IsAdmin: isAdmin(record.Email, s.adminEmail)}, nil
}

func (s *Service) SignOut(ctx context.Context, caller Caller) error {
	return s.store.DeleteSession(ctx, caller.Session)
}

func (s *Service) EmailsOf(ctx context.Context, ids []AccountID) (map[AccountID]Email, error) {
	emails, err := s.store.FindEmails(ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, id := range ids {
		if _, found := emails[id]; !found {
			return nil, ErrAccountNotFound
		}
	}
	return emails, nil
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
