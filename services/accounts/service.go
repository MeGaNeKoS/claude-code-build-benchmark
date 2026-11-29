package accounts

import (
	"context"
	"fmt"
	"time"
)

type Clock interface {
	Now() time.Time
}

type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
}

type Service struct {
	store  Store
	hasher *PasswordHasher
	clock  Clock
}

func NewService(store Store, hasher *PasswordHasher, clock Clock) *Service {
	return &Service{store: store, hasher: hasher, clock: clock}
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
