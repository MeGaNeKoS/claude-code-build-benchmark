package accounts

import (
	"context"
	"errors"
	"io"
	"time"
)

type Store interface {
	CreateAccount(ctx context.Context, account NewAccount) (Account, error)
}

type Service struct {
	store  Store
	hasher *passwordHasher
	now    func() time.Time
}

func NewService(store Store, random io.Reader, now func() time.Time, maxConcurrentHashes int) *Service {
	return &Service{
		store:  store,
		hasher: newPasswordHasher(random, maxConcurrentHashes),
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
