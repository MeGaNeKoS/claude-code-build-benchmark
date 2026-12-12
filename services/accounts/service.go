package accounts

import (
	"context"
	"io"
	"time"
)

type Store interface {
	CreateMember(context.Context, Email, PasswordHash) (ID, error)
	FindIdentity(context.Context, Email) (Identity, bool, error)
	FindAdmin(context.Context) (Identity, bool, error)
	FailureWindow(context.Context, Email, time.Time) (FailureWindow, error)
	FindActor(context.Context, TokenDigest, time.Time) (Actor, bool, error)
	Write(context.Context, func(Writer) error) error
}

type Writer interface {
	FindIdentity(Email) (Identity, bool, error)
	FindAdmin() (Identity, bool, error)
	CreateAdmin(Email, PasswordHash) error
	RotateAdmin(ID, PasswordHash, time.Time) error
	DiscardExpiredFailures(time.Time) error
	FailureWindow(Email, time.Time) (FailureWindow, error)
	AddFailure(Email, time.Time) error
	CreateSession(SessionRecord) error
	RevokeSession(TokenDigest, time.Time) error
}

type Service struct {
	store     Store
	random    io.Reader
	now       func() time.Time
	hashSlots chan struct{}
}

func New(store Store, random io.Reader, now func() time.Time) *Service {
	return &Service{store: store, random: random, now: now, hashSlots: make(chan struct{}, concurrentPasswordHashes)}
}

func (s *Service) Signup(ctx context.Context, credentials Credentials) (Account, error) {
	hash, err := s.derivePassword(ctx, credentials.password)
	if err != nil {
		return Account{}, err
	}
	id, err := s.store.CreateMember(ctx, credentials.email, hash)
	if err != nil {
		return Account{}, err
	}
	return Account{ID: id, Email: credentials.email, Role: RoleMember}, nil
}
