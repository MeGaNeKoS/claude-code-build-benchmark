package accounts

import (
	"context"
	"fmt"
	"time"
)

type AdminCredentials struct {
	Email    string
	Password string
}

type NewAdmin struct {
	Email        Email
	PasswordHash PasswordHash
	CreatedAt    time.Time
}

func (s *Service) EnsureAdmin(ctx context.Context, credentials AdminCredentials) error {
	email, err := ParseEmail(credentials.Email)
	if err != nil {
		return err
	}
	password, err := NewPassword(credentials.Password)
	if err != nil {
		return err
	}
	hash, err := s.hasher.Hash(ctx, password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}
	return s.store.EnsureAdmin(ctx, NewAdmin{
		Email:        email,
		PasswordHash: hash,
		CreatedAt:    s.clock.Now(),
	})
}
