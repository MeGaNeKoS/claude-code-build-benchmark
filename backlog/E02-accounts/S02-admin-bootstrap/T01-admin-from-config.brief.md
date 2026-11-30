# Brief: E02/S02/T01 Admin from config

## Must

1. `accounts.Service.EnsureAdmin(ctx, email, password)` with no account for that email creates one with role `admin` and the hashed password; signing in with that password then works.
   Test: fake store; observe the stored account's role and that its hash verifies the password.
   Missing: the placeholder panics, or no account is stored.
2. With an account already holding that email, it keeps that account's ID, sets role `admin`, and replaces its password hash; the old password no longer verifies.
   Test: fake store seeded with a member; observe same ID, role admin, new password verifies, old does not.
3. Every other account holding role `admin` becomes `member`, in the same store call as Musts 1 and 2.
   Test: fake store seeded with another admin; observe it is a member afterwards, and exactly one admin remains.
4. A second run with the same input leaves the same single admin and changes no ID.
   Test: run twice; observe one admin with the same ID.
5. An email or password that fails the accounts rules returns `*accounts.ValidationError` naming the field, and the store is not called.
   Test: rows for a bad email and an 11 character password; observe the field and no store call.
6. `accountsrepo.Store.EnsureAdmin(ctx, admin)` does Musts 1 to 3 in one write transaction: insert when the email is new, else update role and password hash; then demote every other admin.
   Test: on a temporary database, the three cases of Musts 1 to 3; read back all accounts and observe roles, IDs, and hashes.
   Missing: the other admin keeps its role.
7. `cmd/server` runs `EnsureAdmin` with the configured email and password after migrations and before listening. A `*accounts.ValidationError` exits nonzero with stderr naming `ROOMBOOKING_ADMIN_EMAIL` or `ROOMBOOKING_ADMIN_PASSWORD` for the failing field, and nothing listens.
   Test: start the built binary with an 11 character `ROOMBOOKING_ADMIN_PASSWORD`; observe the nonzero exit, stderr naming the variable, and no `listening` line.
   Missing: the binary starts listening.
8. The configured admin signs in through the API.
   Test: start the built binary as in T05's Must 1 and `POST /v1/sessions` with the configured credentials; observe 201.
9. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Accounts, Admin) holds the rule. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`.

Change map:
- Responsibility: `services/accounts/` gains `EnsureAdmin` (in `service.go`, or a new `admin.go` if `service.go` holds the sign in flow alone); `store.go` of that package gains the `EnsureAdmin` method on `Store`. `repositories/accounts/` gains the transaction (new file `admin.go`). `cmd/server/main.go` gains the call and the mapping of field to variable name.
- Dependency: no new edge. `cmd -> accounts` exists.
- Boundary: configured strings enter accounts through `EnsureAdmin` and are checked there, never in `infrastructure/config`.
- Seam: `accounts.Service` with the fake store; `accountsrepo.Store` on a temporary database; the built binary for Musts 7 and 8.
- Reuse: `ParseEmail`, `checkPasswordLength`, `hashPassword`, `ValidationError`, `FieldProblem`, the ID generator, `Role` constants (`services/accounts`); `storeError`, `rollbackUnlessCommitted` (`repositories/accounts/store.go`); the binary test helpers of `cmd/server` tests.

Function plan, in fill order:

```go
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
```

- `checkCredentials(emailText, password string) (Email, error)`: the email and password rules with every failing field in one `*ValidationError`. If `SignUp` already holds this logic under another name, call that function and use its name here instead.
- `newAccount(email Email, hash PasswordHash, role Role) (Account, error)`: a fresh ID and created at from the clock. Reuse the one `SignUp` uses if it exists.
- `Store.EnsureAdmin(ctx context.Context, admin Account) error`: the contract of Must 6. The ID and created at of `admin` are used only when the email is new.
- In `cmd/server`, `run` calls `accountService.EnsureAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword)` after opening the database and before `net.Listen`; a `*accounts.ValidationError` becomes an error whose text names the variable for each field, through one function `adminConfigError(err error) error`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "One admin, created at startup from config." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
