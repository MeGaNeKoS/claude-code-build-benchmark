package accounts

import (
	"context"
	"errors"
)

func isAdmin(email, adminEmail Email) bool {
	return email == adminEmail
}

func (s *Service) EnsureAdmin(ctx context.Context, rawPassword string) error {
	password, err := ParsePassword(rawPassword)
	if err != nil {
		return collectProblems(err)
	}
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return err
	}
	_, err = s.store.CreateAccount(ctx, NewAccount{Email: s.adminEmail, PasswordHash: hash, CreatedAt: s.now()})
	if errors.Is(err, ErrEmailTaken) {
		return nil
	}
	return err
}
