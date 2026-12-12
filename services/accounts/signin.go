package accounts

import (
	"context"
	"time"
)

const (
	signInWindow       = 15 * time.Minute
	signInFailureLimit = 5
)

type signInAttempt struct {
	email    Email
	identity Identity
	token    BearerToken
}

func (s *Service) SignIn(ctx context.Context, credentials Credentials) (Session, error) {
	now := s.now()
	window, err := s.store.FailureWindow(ctx, credentials.email, now.Add(-signInWindow))
	if err != nil {
		return Session{}, err
	}
	if err := checkFailureLimit(window, now); err != nil {
		return Session{}, err
	}
	attempt, err := s.prepareSignIn(ctx, credentials)
	if err != nil {
		return Session{}, err
	}
	var session Session
	err = s.store.Write(ctx, func(writer Writer) error {
		var err error
		session, err = s.recordSignIn(writer, attempt)
		return err
	})
	if err != nil {
		return Session{}, err
	}
	if session.Token == "" {
		return Session{}, ErrInvalidCredentials
	}
	return session, nil
}

func (s *Service) prepareSignIn(ctx context.Context, credentials Credentials) (signInAttempt, error) {
	identity, found, err := s.store.FindIdentity(ctx, credentials.email)
	if err != nil {
		return signInAttempt{}, err
	}
	attempt := signInAttempt{email: credentials.email, identity: identity}
	password := credentials.password
	hash := identity.Hash
	valid := validPassword(password)
	if !found || !valid {
		hash = dummyPasswordHash()
	}
	if !valid {
		password = "invalid sign in input"
	}
	matches, err := s.passwordMatches(ctx, password, hash)
	if err != nil || !found || !valid || !matches {
		return attempt, err
	}
	attempt.token, err = s.newToken()
	return attempt, err
}

func (s *Service) recordSignIn(writer Writer, attempt signInAttempt) (Session, error) {
	now := s.now()
	cutoff := now.Add(-signInWindow)
	if err := writer.DiscardExpiredFailures(cutoff); err != nil {
		return Session{}, err
	}
	window, err := writer.FailureWindow(attempt.email, cutoff)
	if err != nil {
		return Session{}, err
	}
	if err := checkFailureLimit(window, now); err != nil {
		return Session{}, err
	}
	if attempt.token == "" {
		return Session{}, writer.AddFailure(attempt.email, now)
	}
	current, found, err := writer.FindIdentity(attempt.email)
	if err != nil {
		return Session{}, err
	}
	if !found || current.Account.ID != attempt.identity.Account.ID || !samePasswordHash(current.Hash, attempt.identity.Hash) {
		return Session{}, writer.AddFailure(attempt.email, now)
	}
	expires := time.Unix(now.Add(sessionLifetime).Unix(), 0).UTC()
	record := SessionRecord{Digest: digestToken(attempt.token), AccountID: current.Account.ID, ExpiresAt: expires}
	if err := writer.CreateSession(record); err != nil {
		return Session{}, err
	}
	return Session{Token: attempt.token, ExpiresAt: expires}, nil
}

func checkFailureLimit(window FailureWindow, now time.Time) error {
	if window.Count < signInFailureLimit {
		return nil
	}
	return &RateLimited{Remaining: window.Oldest.Add(signInWindow).Sub(now)}
}
