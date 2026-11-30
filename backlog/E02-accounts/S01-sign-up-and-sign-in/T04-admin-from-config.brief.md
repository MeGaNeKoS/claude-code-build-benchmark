# Brief: E02/S01/T04 Admin from config

Read `ARCHITECTURE.md` first (its Admin default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. See each new test fail before its code exists, and say so in the report.

## Must

1. After startup, the configured admin email signs in with the configured password, and `GET /v1/me` answers role `admin`.
   Test: `tests/accounts/admin_positive_test.go`, a program built by the harness with a known admin email and password, observing sign in 201 and `/v1/me` role `admin`. Missing: sign in answers 401.
2. A restart with a different configured password: the new password signs in, the old one answers 401.
   Test: positive file, a second program on the same database file with a new admin password. Missing: the new password answers 401.
3. A restart with a different configured admin email: the new account is admin, the previous admin account answers `/v1/me` with role `member` (its existing token keeps working, now as member), and the users table holds exactly one admin.
   Test: positive file, a second program with a new admin email, observing both accounts' roles and the count read from the database file. Missing: two admins.
4. A member account whose email becomes the configured admin email is promoted and takes the configured password: its old password answers 401, the configured one signs in as admin.
   Test: positive file: sign up a member, build a second program on the same file whose admin email is that member's email (in another case), observing the role and both passwords. Missing: role `member`.
5. A configured admin email or password that breaks the sign up rules stops startup: the binary exits 1 with stderr naming `ROOMBOOKING_ADMIN_EMAIL` or `ROOMBOOKING_ADMIN_PASSWORD`; both wrong names both.
   Test: `tests/server/startup_negative_test.go`, rows added to the existing configuration table: an admin email `not-an-address`, an admin password of 11 characters, and both. Missing: the binary starts.
6. Sign up has no way to create an admin: a body with a `role` field answers 400 (already true from T01), and a sign up whose email equals the admin's answers 409 `email_taken`.
   Test: `tests/accounts/admin_negative_test.go`, the second case. Missing: n/a for the first (T01's test holds it); the second answers 201 if the admin is not created at startup.
7. Admin setup runs in one transaction: a failure part way leaves the previous admin in place.
   Test: none through a route can cause it; covered by the store method being one transaction, which the report names with its line.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/accounts/admin.go`: `EnsureAdmin`, the rule that the configured account is the one admin.
- `repositories/accounts/users.go`: `EnsureSoleAdmin`, one transaction.
- `app/app.go`: calls `EnsureAdmin` after migrating, and turns its validation error into an error naming the configuration variables.
- `infrastructure/config/config.go`: exports the two variable names as constants if `app` needs them (it does, to name them).

Dependency: app -> config (exists). `accounts` never imports `config`.

Boundary: `*accounts.ValidationError` from `EnsureAdmin` -> a startup error naming `ROOMBOOKING_ADMIN_EMAIL` for field `email` and `ROOMBOOKING_ADMIN_PASSWORD` for field `password` (app converts; `main` prints it and exits 1 as it does for config errors).

Seam: `testapp.New` and a second program on the same file for Musts 1 to 4 and 6; the binary for Must 5.

Reuse: `ParseEmail`, `checkPassword`, `hashPassword`, `ValidationError`, `RoleAdmin`, `RoleMember`, `NewUser`, `app.Build`, `testapp.New` with its options for admin email, password, and database path (add those options if absent), the configuration test table in `tests/server/startup_negative_test.go`.

### Function plan

`services/accounts`
- `func (s *Service) EnsureAdmin(ctx context.Context, rawEmail, rawPassword string) error`: `ParseEmail` and `checkPassword`, failures joined into one `*ValidationError`; `hashPassword`; `store.EnsureSoleAdmin(ctx, email, hash, now)`.
- `Store` gains `EnsureSoleAdmin(ctx context.Context, email Email, passwordHash string, now time.Time) error`.

`repositories/accounts`
- `func (s *Store) EnsureSoleAdmin(ctx, email, passwordHash, now) error`: in one transaction, set `role = 'member'` on every admin whose email differs, then insert the account as admin with the hash, or on an email conflict update its role to admin and its hash. Commit; roll back on every other exit.

`app`
- `Build` after `sqlite.Migrate`: `accountsService.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword)`; on a `*accounts.ValidationError` return an error naming each variable (through `config.VariableError` so the message format matches); on any other error return it wrapped; close the database on failure.

Quoted from the user: "One admin, created at startup from config."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and that it failed before its code; for Must 7, the transaction's lines. List the files created or changed. Give the final output of the commands in Must 8.
