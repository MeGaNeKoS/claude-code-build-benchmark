package accounts

import (
	"context"
	"time"
)

type Store interface {
	CreateAccount(ctx context.Context, account Account) error
	AccountByEmail(ctx context.Context, email Email) (Account, error)
	AccountByID(ctx context.Context, id AccountID) (Account, error)
	EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error)
	CreateSession(ctx context.Context, session Session) error
	SessionByTokenHash(ctx context.Context, hash TokenHash) (Session, error)
	DeleteSession(ctx context.Context, hash TokenHash) error
	RecordSignInAttempt(ctx context.Context, attempt SignInAttempt) error
	ClearSignInFailures(ctx context.Context, email Email) error
	EnsureAdmin(ctx context.Context, admin Account) error
	PurgeStale(ctx context.Context, cutoffs PurgeCutoffs) error
}

type PurgeCutoffs struct {
	SessionsExpiredBy  time.Time
	FailuresAtOrBefore time.Time
}

type SignInAttempt struct {
	Email Email
	At    time.Time
	Since time.Time
	Allow func(failures []time.Time) error
}

type Session struct {
	TokenHash TokenHash
	AccountID AccountID
	ExpiresAt time.Time
}
