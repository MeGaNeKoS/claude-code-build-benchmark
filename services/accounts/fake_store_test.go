package accounts

import (
	"context"
	"sync"
	"testing"
	"time"
)

type fakeStore struct {
	mutex          sync.Mutex
	accounts       map[AccountID]Account
	sessions       map[TokenHash]Session
	failures       map[Email][]time.Time
	sessionLookups int
	adminWrites    int
}

func newFakeStore() *fakeStore {
	return &fakeStore{
		accounts: map[AccountID]Account{},
		sessions: map[TokenHash]Session{},
		failures: map[Email][]time.Time{},
	}
}

func (f *fakeStore) CreateAccount(_ context.Context, account Account) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, existing := range f.accounts {
		if existing.Email == account.Email {
			return ErrEmailTaken
		}
	}
	f.accounts[account.ID] = account
	return nil
}

func (f *fakeStore) AccountByEmail(_ context.Context, email Email) (Account, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, account := range f.accounts {
		if account.Email == email {
			return account, nil
		}
	}
	return Account{}, ErrAccountNotFound
}

func (f *fakeStore) AccountByID(_ context.Context, id AccountID) (Account, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	account, found := f.accounts[id]
	if !found {
		return Account{}, ErrAccountNotFound
	}
	return account, nil
}

func (f *fakeStore) EmailsByID(_ context.Context, ids []AccountID) (map[AccountID]Email, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	emails := map[AccountID]Email{}
	for _, id := range ids {
		if account, found := f.accounts[id]; found {
			emails[id] = account.Email
		}
	}
	return emails, nil
}

func (f *fakeStore) CreateSession(_ context.Context, session Session) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.sessions[session.TokenHash] = session
	return nil
}

func (f *fakeStore) SessionByTokenHash(_ context.Context, hash TokenHash) (Session, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.sessionLookups++
	session, found := f.sessions[hash]
	if !found {
		return Session{}, ErrSessionNotFound
	}
	return session, nil
}

func (f *fakeStore) DeleteSession(_ context.Context, hash TokenHash) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if _, found := f.sessions[hash]; !found {
		return ErrSessionNotFound
	}
	delete(f.sessions, hash)
	return nil
}

func (f *fakeStore) RecordSignInAttempt(_ context.Context, attempt SignInAttempt) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	var recent []time.Time
	for _, at := range f.failures[attempt.Email] {
		if !at.Before(attempt.Since) {
			recent = append(recent, at)
		}
	}
	if err := attempt.Allow(recent); err != nil {
		return err
	}
	f.failures[attempt.Email] = append(f.failures[attempt.Email], attempt.At)
	return nil
}

func (f *fakeStore) ClearSignInFailures(_ context.Context, email Email) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	delete(f.failures, email)
	return nil
}

func (f *fakeStore) EnsureAdmin(_ context.Context, admin Account) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.adminWrites++
	target := admin
	for _, existing := range f.accounts {
		if existing.Email == admin.Email {
			target = existing
			target.Role = RoleAdmin
			target.PasswordHash = admin.PasswordHash
		}
	}
	for id, existing := range f.accounts {
		if existing.Role == RoleAdmin && id != target.ID {
			existing.Role = RoleMember
			f.accounts[id] = existing
		}
	}
	f.accounts[target.ID] = target
	return nil
}

func (f *fakeStore) PurgeStale(_ context.Context, cutoffs PurgeCutoffs) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for hash, session := range f.sessions {
		if !session.ExpiresAt.After(cutoffs.SessionsExpiredBy) {
			delete(f.sessions, hash)
		}
	}
	for email, attempts := range f.failures {
		var recent []time.Time
		for _, at := range attempts {
			if at.After(cutoffs.FailuresAtOrBefore) {
				recent = append(recent, at)
			}
		}
		if len(recent) == 0 {
			delete(f.failures, email)
			continue
		}
		f.failures[email] = recent
	}
	return nil
}

func (f *fakeStore) accountsWithRole(role Role) []Account {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	var matching []Account
	for _, account := range f.accounts {
		if account.Role == role {
			matching = append(matching, account)
		}
	}
	return matching
}

func (f *fakeStore) writeCount() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.adminWrites
}

func (f *fakeStore) failureCount(email Email) int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return len(f.failures[email])
}

func (f *fakeStore) sessionCount() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return len(f.sessions)
}

func (f *fakeStore) lookupCount() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.sessionLookups
}

func (f *fakeStore) storeSession(t *testing.T, account Account, token Token, expiresAt time.Time) {
	t.Helper()
	session := Session{TokenHash: hashToken(token), AccountID: account.ID, ExpiresAt: expiresAt}
	if err := f.CreateSession(context.Background(), session); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
}
