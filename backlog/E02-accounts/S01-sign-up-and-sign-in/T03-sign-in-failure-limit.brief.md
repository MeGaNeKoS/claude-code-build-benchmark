# Brief: E02/S01/T03 Sign in failure limit

## Must

1. Each sign in attempt for an email that `ParseEmail` accepts is counted as a failure before its password is checked, in the same transaction that checks the lock, so simultaneous attempts cannot get past the limit. A successful sign in then deletes every failure for that email, so it is not counted.
2. While an email has 5 or more failures in the 15 minutes before the clock's time, `POST /sessions` for it answers 429 `sign_in_locked`, even with the right password, without deriving a hash, and without counting the attempt. The response carries `Retry-After` in whole seconds, rounded up, until the earliest moment the count would drop below 5 (with exactly 5 failures, when the oldest is 15 minutes old).
3. An unknown email is limited the same way as a known one. An email `ParseEmail` refuses answers 401 `invalid_credentials` and is not counted.
4. An attempt that fails for a reason other than wrong credentials (a store or hasher error) stays counted.
5. Failures live in a new reversible migration `migrations/00004_sign_in_failures.sql`: `sign_in_failures(id INTEGER PRIMARY KEY, email TEXT NOT NULL, failed_at INTEGER NOT NULL)` with an index on `(email, failed_at)`; instants are UTC Unix seconds. Failures older than the window for that email are deleted in the same transaction that admits the next attempt. A restart does not clear them.
6. `Retry-After` is set by `WriteProblem` from a field on `AppError`, so no handler sets it by hand.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` Accounts decisions bind this task.

### Change map

- **Responsibility.** `services/accounts/sign_in_limit.go` (new): the limit, the window, the lock rule, `SignInLockedError`. `services/accounts/service.go`: `SignIn` reshaped, `admitSignInAttempt`, the grown `Store` port. `repositories/accounts/store.go`: the attempt transaction and clearing. `server/rest/problem.go`: the `sign_in_locked` code (429), `AppError.RetryAfter`, `WriteProblem` setting the header, the mapping. `migrations/00004_sign_in_failures.sql`.
- **Dependency.** No new edge.
- **Boundary.** Failure rows become `[]time.Time` in the store. `SignInLockedError` becomes 429 with `Retry-After` only in `server/rest/problem.go`.
- **Seam.** `POST /sessions`.
- **Reuse.** `ParseEmail`, `NewPassword`, `verifyCredentials`, `startSession`, `ErrInvalidCredentials`, `Clock` (`services/accounts/`); `Store` (`repositories/accounts/store.go`); `WriteProblem`, `AppError`, `NewAppError`, `toAppError`, `newProblemCode` (`server/rest/problem.go`). Library: `database/sql` transactions, `sort`, `math.Ceil` or integer rounding up.

### Function plan

```go
// services/accounts/service.go
type Store interface {
	// existing methods, plus:
	// RecordSignInAttempt runs in one transaction: delete the email's failures at or before since, load the rest,
	// call admit with them; if admit returns an error, roll back and return it; otherwise insert a failure at attemptAt and commit.
	RecordSignInAttempt(ctx context.Context, attempt SignInAttempt, admit func(recentFailures []time.Time) error) error
	ClearSignInFailures(ctx context.Context, email Email) error
}

type SignInAttempt struct {
	Email     Email
	AttemptAt time.Time
	Since     time.Time
}

func (s *Service) SignIn(ctx context.Context, request SignInRequest) (SignedIn, error) {
	email, err := ParseEmail(request.Email)                     // refused -> ErrInvalidCredentials
	err = s.admitSignInAttempt(ctx, email)                      // *SignInLockedError, or a store error
	password, err := NewPassword(request.Password)              // refused -> ErrInvalidCredentials (the attempt stays counted)
	accountID, err := s.verifyCredentials(ctx, email, password) // unchanged
	err = s.store.ClearSignInFailures(ctx, email)
	return s.startSession(ctx, accountID)
}

// admitSignInAttempt reads the clock once and records the attempt with refuseWhenLocked as the admit rule.
func (s *Service) admitSignInAttempt(ctx context.Context, email Email) error
```

`parseCredentials` is removed: `SignIn` now parses the two values apart, with the lock check between them.

```go
// services/accounts/sign_in_limit.go
const ( maxSignInFailures = 5; signInFailureWindow = 15 * time.Minute )

type SignInLockedError struct{ RetryAfter time.Duration }
func (e *SignInLockedError) Error() string

func signInAttempt(email Email, now time.Time) SignInAttempt // Since = now minus the window
// refuseWhenLocked returns nil below the limit; otherwise a *SignInLockedError whose RetryAfter runs to the moment the count drops below the limit.
func refuseWhenLocked(recentFailures []time.Time, now time.Time) error
```

```go
// repositories/accounts/store.go
func (s *Store) RecordSignInAttempt(ctx context.Context, attempt accountsservice.SignInAttempt, admit func([]time.Time) error) error // rollback registered once with defer
func (s *Store) ClearSignInFailures(ctx context.Context, email accountsservice.Email) error
```

```go
// server/rest/problem.go
// AppError gains RetryAfter time.Duration; WriteProblem sets Retry-After (whole seconds, rounded up) when it is above zero.
// toAppError maps *accountsservice.SignInLockedError (errors.As) to 429 sign_in_locked with its RetryAfter.
```

### Rules

From the user, this session: "Limit failed sign ins: 5 failures for one email in 15 minutes, then refused until the window passes. No other rate limiting." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests or commands you ran and what came back. For 2, show the lock releasing; moving stored `failed_at` values back in the scratch database is an acceptable way to pass time. For each What Breaks line under "A Store" and "A Duty Owed On Every Exit", name the function that handles it.
