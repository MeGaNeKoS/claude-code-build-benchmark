package accounts

import (
	"context"
	"errors"
	"io"
	"runtime"
	"time"
)

type Role string

const (
	Admin  Role = "admin"
	Member Role = "member"
)

type Email string

type Principal struct {
	ID    int64
	Email Email
	Role  Role
}

type Record struct {
	Principal
	Password Hash
}

type Store interface {
	SessionStore
	Administrator(context.Context) (*Record, error)
	Create(context.Context, Record) (Principal, error)
	Rotate(context.Context, int64, Hash) error
}

type Service struct {
	attempts signIns
	store    Store
	now      func() time.Time
	random   io.Reader
	hashing  chan struct{}
}

func New(store Store, now func() time.Time, random io.Reader) *Service {
	return &Service{store: store, now: now, random: random, hashing: make(chan struct{}, runtime.GOMAXPROCS(0))}
}

type Refusal string

func (r Refusal) Error() string { return string(r) }

const ErrEmailTaken Refusal = "email_taken"

func (s *Service) Bootstrap(ctx context.Context, email, password string) error {
	address, err := validate(email, password)
	if err != nil {
		return err
	}
	if err = s.store.Prune(ctx, cutoffs(s.now())); err != nil {
		return err
	}
	current, err := s.store.Administrator(ctx)
	if err != nil {
		return err
	}
	if current == nil {
		_, err = s.create(ctx, Principal{Email: address, Role: Admin}, password)
		return err
	}
	if current.Email != address {
		return errors.New("ADMIN_EMAIL differs from existing administrator")
	}
	match, err := s.matches(ctx, current.Password, password)
	if err != nil || match {
		return err
	}
	hash, err := s.hash(ctx, password)
	if err != nil {
		return err
	}
	return s.store.Rotate(ctx, current.ID, hash)
}

func (s *Service) Register(ctx context.Context, email, password string) (Principal, error) {
	address, err := validate(email, password)
	if err != nil {
		return Principal{}, err
	}
	return s.create(ctx, Principal{Email: address, Role: Member}, password)
}

func (s *Service) create(ctx context.Context, user Principal, password string) (Principal, error) {
	hash, err := s.hash(ctx, password)
	if err != nil {
		return Principal{}, err
	}
	return s.store.Create(ctx, Record{Principal: user, Password: hash})
}
