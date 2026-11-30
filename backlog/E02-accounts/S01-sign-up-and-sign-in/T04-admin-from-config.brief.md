# Brief: E02/S01/T04 Admin from configuration

## Must

1. Starting with no account for `ROOMBOOKING_ADMIN_EMAIL` creates it, normalized, with `ROOMBOOKING_ADMIN_PASSWORD` hashed like any sign up, before the server listens; `POST /sessions` with those values then answers 201.
2. Starting again with a different `ROOMBOOKING_ADMIN_PASSWORD` (valid) leaves the stored hash unchanged: the old password still signs in, the new one gets 401.
3. An `ROOMBOOKING_ADMIN_PASSWORD` outside 12 to 128 code points, or an `ROOMBOOKING_ADMIN_EMAIL` that `accounts.ParseEmail` refuses, stops startup with exit 1 and a log line naming that variable, whether or not the admin account exists. The password value appears in no log.
4. `accounts.Caller` carries `IsAdmin`, true only when the caller's email equals the normalized configured admin email. Shown through a scratch entry in an ignored folder (deleted afterwards) that builds the accounts service the way `app.Build` does, over a scratch database, signs in as the admin and as another account, and prints `IsAdmin` for each from `Service.Authenticate`. `app.Program` exports nothing that `cmd/roombooking` does not use: no `Accounts` field.
5. `accounts.NewService` takes one named structure instead of its current four parameters plus the admin email (the card's limit of three parameters); `app.Build` is its only caller.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Admin). No tests: the user asked for none.

Quoted from the user: "One admin, created at startup from config." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/accounts`: the admin rule and creating the admin account. `app`: calling it at startup and naming the variable on failure. `infrastructure/config`: exporting the two variable names so app can name them.
- **Dependency.** No new edge (app -> config, accounts already exist). config imports nothing from the project.
- **Boundary.** Raw config strings to `accounts.Email` and `accounts.Password` in accounts; an `*accounts.InvalidInputError` to a `*config.VariableError` in app.
- **Seam.** Startup of the binary, then `POST /sessions`; `Service.Authenticate` for Must 4.
- **Reuse.** `ParseEmail`, `ParsePassword`, `passwordHasher.hash`, `ErrEmailTaken`, `InvalidInputError`, `FieldProblem`, `Service.Authenticate`, `Caller`, `Store.CreateAccount`, `NewService` (`services/accounts`); `config.VariableError`, `envAdminEmail`, `envAdminPassword` (`infrastructure/config/config.go`); `app.Build` (`app/app.go`).

### Function plan

```go
// services/accounts/service.go
type ServiceConfig struct {
	Store               Store
	Random              io.Reader
	Now                 func() time.Time
	MaxConcurrentHashes int
	AdminEmail          Email
}
func NewService(config ServiceConfig) *Service

// services/accounts/admin.go
func isAdmin(email, adminEmail Email) bool
func (s *Service) EnsureAdmin(ctx context.Context, rawPassword string) error
//   password, err := ParsePassword(rawPassword)             -> *InvalidInputError with field "password"
//   hash, err := s.hasher.hash(ctx, password)
//   _, err = s.store.CreateAccount(ctx, NewAccount{Email: s.adminEmail, PasswordHash: hash, CreatedAt: s.now()})
//   ErrEmailTaken -> nil (the admin exists and stays as it is)

// services/accounts/session.go: Caller gains IsAdmin bool; Authenticate sets it with isAdmin.

// infrastructure/config/config.go: export AdminEmailVariable and AdminPasswordVariable
// (the existing envAdminEmail and envAdminPassword, renamed), used by Load as now.

// app/app.go
//   adminEmail, err := accounts.ParseEmail(cfg.AdminEmail)   -> &config.VariableError{Name: config.AdminEmailVariable, Reason}
//   service := accounts.NewService(accounts.ServiceConfig{...})
//   ensureAdmin(ctx, service, cfg.AdminPassword)               -> &config.VariableError{Name: config.AdminPasswordVariable, Reason}
// On either failure the database is closed before Build returns the error.
func ensureAdmin(ctx context.Context, service *accounts.Service, password string) error
```

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the command and output: the first start and its sign in, the second start with a new password and both sign ins, each refused startup's log line and exit code, the scratch `IsAdmin` output. The commit hash.
