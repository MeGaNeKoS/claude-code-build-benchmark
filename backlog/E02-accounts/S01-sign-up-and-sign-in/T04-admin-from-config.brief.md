# Brief: E02/S01/T04 Admin from config

## Must

1. At startup, with no account for `ROOMBOOKING_ADMIN_EMAIL` (compared after `ParseEmail` lowercases it), an account is created with role `admin` and a hash of `ROOMBOOKING_ADMIN_PASSWORD`, and `POST /sessions` with those values signs in.
2. With an account for that email already present, its role becomes `admin` and its password hash is left exactly as stored.
3. After startup exactly one account has role `admin`: any other account holding it is set to `person`, in the same transaction as 1 or 2.
4. An admin email `ParseEmail` refuses stops startup with exit code 1 and a log line naming `ROOMBOOKING_ADMIN_EMAIL`; a password `NewPassword` refuses does the same naming `ROOMBOOKING_ADMIN_PASSWORD`. The database is closed before `app.Build` returns the error.
5. The server does not listen until the admin account is in place.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` Accounts decisions bind this task.

### Change map

- **Responsibility.** `services/accounts/admin.go` (new): `EnsureAdmin` and its request type. `services/accounts/service.go`: the `Store` port gains `EnsureAdmin`. `repositories/accounts/store.go`: the admin transaction. `infrastructure/config/config.go`: `AdminEmailVariable` and `AdminPasswordVariable` exported (rename the two unexported constants; every use follows). `app/app.go`: calling `EnsureAdmin` during `Build` and turning its refusals into `config.VariableError`.
- **Dependency.** app -> config, accounts (existing). No new edge; config still imports no project package.
- **Boundary.** Config strings become `Email` and `Password` inside accounts, through `ParseEmail` and `NewPassword`. Their refusals become `config.VariableError` in app.
- **Seam.** Process startup through `cmd/roombooking`, then `POST /sessions`.
- **Reuse.** `ParseEmail`, `NewPassword`, `PasswordHasher.Hash`, `ErrInvalidEmail`, `ErrPasswordLength`, `RoleAdmin`, `RolePerson`, `Clock` (`services/accounts/`); `Store` (`repositories/accounts/store.go`); `config.VariableError`, `config.Config` (`infrastructure/config/config.go`); `app.Build` (`app/app.go`).

### Function plan

```go
// services/accounts/admin.go
type AdminCredentials struct{ Email, Password string }

type NewAdmin struct {
	Email        Email
	PasswordHash PasswordHash
	CreatedAt    time.Time
}

func (s *Service) EnsureAdmin(ctx context.Context, credentials AdminCredentials) error {
	email, err := ParseEmail(credentials.Email)       // ErrInvalidEmail, unwrapped
	password, err := NewPassword(credentials.Password) // ErrPasswordLength, unwrapped
	hash, err := s.hasher.Hash(ctx, password)
	return s.store.EnsureAdmin(ctx, NewAdmin{Email: email, PasswordHash: hash, CreatedAt: s.clock.Now()})
}
```

```go
// services/accounts/service.go, Store gains:
// EnsureAdmin, in one transaction: insert the account as admin, or when the email exists set its role to admin
// and leave its hash; then set every other admin to person.
EnsureAdmin(ctx context.Context, admin NewAdmin) error
```

```go
// repositories/accounts/store.go
func (s *Store) EnsureAdmin(ctx context.Context, admin accountsservice.NewAdmin) error // rollback registered once with defer
```

```go
// app/app.go, inside Build after the accounts service exists:
if err := accounts.EnsureAdmin(ctx, accountsservice.AdminCredentials{Email: cfg.AdminEmail, Password: cfg.AdminPassword}); err != nil {
	return nil, closeAfterBuildFailure(db, adminConfigError(err))
}

// adminConfigError turns ErrInvalidEmail and ErrPasswordLength into config.VariableError naming the variable; any other error is wrapped and returned.
func adminConfigError(err error) error
// closeAfterBuildFailure closes the database and returns the cause, joined with a close error if there is one.
func closeAfterBuildFailure(db *sql.DB, cause error) error
```

### Rules

From the user, this session: "One admin, created at startup from config." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the commands you ran and what came back (for 2, the stored hash before and after a restart; for 3, the roles after starting with a second admin email). For each What Breaks line under "A Store" and "A Command", name the function that handles it.
