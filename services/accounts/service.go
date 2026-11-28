package accounts

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

const sessionLifetime = 24 * time.Hour

type Deps struct {
	Store          Store
	Now            func() time.Time
	Random         io.Reader
	HashIterations int
	HashSlots      int
}

type Service struct {
	store          Store
	now            func() time.Time
	random         io.Reader
	hashIterations int
	slots          chan struct{}
	dummyHash      PasswordHash
	onHashStart    func()
}

func NewService(deps Deps) (*Service, error) {
	if err := checkDeps(deps); err != nil {
		return nil, err
	}
	service := &Service{
		store:          deps.Store,
		now:            deps.Now,
		random:         deps.Random,
		hashIterations: deps.HashIterations,
		slots:          make(chan struct{}, deps.HashSlots),
		onHashStart:    func() {},
	}
	dummy, err := service.newPasswordHash(absentAccountPassword)
	if err != nil {
		return nil, err
	}
	service.dummyHash = dummy
	return service, nil
}

func checkDeps(deps Deps) error {
	if deps.Store == nil {
		return fmt.Errorf("%w: Store is nil", errInvalidDeps)
	}
	if deps.Now == nil {
		return fmt.Errorf("%w: Now is nil", errInvalidDeps)
	}
	if deps.Random == nil {
		return fmt.Errorf("%w: Random is nil", errInvalidDeps)
	}
	if deps.HashIterations < 1 {
		return fmt.Errorf("%w: HashIterations is %d", errInvalidDeps, deps.HashIterations)
	}
	if deps.HashSlots < 1 {
		return fmt.Errorf("%w: HashSlots is %d", errInvalidDeps, deps.HashSlots)
	}
	return nil
}

func (s *Service) SignUp(ctx context.Context, emailText, password string) (Account, error) {
	email, err := checkCredentials(emailText, password)
	if err != nil {
		return Account{}, err
	}
	hash, err := s.hashPassword(ctx, password)
	if err != nil {
		return Account{}, err
	}
	account, err := s.newAccount(email, hash, RoleMember)
	if err != nil {
		return Account{}, err
	}
	if err := s.store.CreateAccount(ctx, account); err != nil {
		return Account{}, err
	}
	return account, nil
}

func (s *Service) newAccount(email Email, hash PasswordHash, role Role) (Account, error) {
	id, err := newAccountID(s.random)
	if err != nil {
		return Account{}, err
	}
	return Account{ID: id, Email: email, Role: role, PasswordHash: hash, CreatedAt: s.now()}, nil
}

func (s *Service) SignIn(ctx context.Context, emailText, password string) (Token, error) {
	email, err := ParseEmail(emailText)
	if err != nil {
		return "", s.refuseAfterDummyHash(ctx, password)
	}
	now := s.now()
	if err := s.store.RecordSignInAttempt(ctx, signInAttempt(email, now)); err != nil {
		return "", err
	}
	account, err := s.accountForSignIn(ctx, email, password)
	if err != nil {
		return "", err
	}
	if err := s.store.ClearSignInFailures(ctx, email); err != nil {
		return "", err
	}
	return s.startSession(ctx, account.ID, now)
}

func (s *Service) Authenticate(ctx context.Context, token Token) (Caller, error) {
	if !isWellFormedToken(token) {
		return Caller{}, ErrUnauthenticated
	}
	session, err := s.liveSession(ctx, token)
	if err != nil {
		return Caller{}, err
	}
	account, err := s.store.AccountByID(ctx, session.AccountID)
	if err != nil {
		return Caller{}, err
	}
	return Caller{ID: account.ID, Email: account.Email, Role: account.Role}, nil
}

func (s *Service) SignOut(ctx context.Context, token Token) error {
	err := s.store.DeleteSession(ctx, hashToken(token))
	if errors.Is(err, ErrSessionNotFound) {
		return ErrUnauthenticated
	}
	return err
}

func (s *Service) EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error) {
	return s.store.EmailsByID(ctx, ids)
}

func (s *Service) liveSession(ctx context.Context, token Token) (Session, error) {
	session, err := s.store.SessionByTokenHash(ctx, hashToken(token))
	if errors.Is(err, ErrSessionNotFound) {
		return Session{}, ErrUnauthenticated
	}
	if err != nil {
		return Session{}, err
	}
	if !s.now().Before(session.ExpiresAt) {
		return Session{}, ErrUnauthenticated
	}
	return session, nil
}

func (s *Service) accountForSignIn(ctx context.Context, email Email, password string) (Account, error) {
	account, err := s.store.AccountByEmail(ctx, email)
	if errors.Is(err, ErrAccountNotFound) {
		return Account{}, s.refuseAfterDummyHash(ctx, password)
	}
	if err != nil {
		return Account{}, err
	}
	matches, err := s.verifyPassword(ctx, account.PasswordHash, password)
	if err != nil {
		return Account{}, err
	}
	if !matches {
		return Account{}, ErrInvalidCredentials
	}
	return account, nil
}

func (s *Service) refuseAfterDummyHash(ctx context.Context, password string) error {
	if _, err := s.verifyPassword(ctx, s.dummyHash, password); err != nil {
		return err
	}
	return ErrInvalidCredentials
}

func (s *Service) startSession(ctx context.Context, id AccountID, now time.Time) (Token, error) {
	token, err := newToken(s.random)
	if err != nil {
		return "", err
	}
	session := Session{TokenHash: hashToken(token), AccountID: id, ExpiresAt: now.Add(sessionLifetime)}
	if err := s.store.CreateSession(ctx, session); err != nil {
		return "", err
	}
	return token, nil
}
