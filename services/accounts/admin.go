package accounts

import (
	"context"
)

func (s *Service) EnsureAdmin(ctx context.Context, emailText, password string) error {
	email, err := checkCredentials(emailText, password)
	if err != nil {
		return err
	}
	hash, err := s.hashPassword(ctx, password)
	if err != nil {
		return err
	}
	admin, err := s.newAccount(email, hash, RoleAdmin)
	if err != nil {
		return err
	}
	return s.store.EnsureAdmin(ctx, admin)
}

func checkCredentials(emailText, password string) (Email, error) {
	email, problems := checkSignUpFields(emailText, password)
	if len(problems) > 0 {
		return "", &ValidationError{Fields: problems}
	}
	return email, nil
}
