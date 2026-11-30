# Brief: E02/S01/T01 Accounts store

## Must

1. `ARCHITECTURE.md` reads `go.mod` declares `go 1.26.0` (in Toolchain and repository) and its Dependencies section gains `accounts store -> sqlite` and `booking store -> sqlite`; the Modules row for sqlite reads "opening the database, connection settings, running migrations, telling a duplicate value and a busy database from other driver errors". `ARCHITECTURE.md` stays untracked; it is not committed.
   Check: `rg -n 'go 1.26.0|store -> sqlite|duplicate value' ARCHITECTURE.md` shows the four lines.
2. `sqlite.IsUniqueViolation(err)` is true exactly for a driver error reporting a unique or primary key constraint violation, wrapped or not; `sqlite.IsBusy(err)` is true exactly for a driver error reporting the database busy or locked, wrapped or not. Both are false for nil, for `sql.ErrNoRows`, and for any other constraint violation.
   Test: in `infrastructure/sqlite`, on a temporary database: a duplicate insert into a table with a unique column (unique true, busy false); a foreign key violation (both false); a `CHECK` violation (both false); the duplicate error wrapped with `fmt.Errorf("%w")` (unique true); a write held past the busy timeout by a second pool's open write transaction (busy true), under a 15 s limit, the holder rolled back on every exit; nil and `sql.ErrNoRows` (both false).
   Missing: the placeholders panic, or a `CHECK` violation counts as unique.
3. A goose migration in `migrations/` creates `accounts` (ID primary key, email unique and not null, role limited to `member` and `admin` by a check, password hash, created at as Unix seconds), `sessions` (token hash primary key, account ID referencing `accounts`, expires at as Unix seconds), and `sign_in_failures` (email, failed at as Unix seconds, indexed on email and failed at). This is the first `.sql` file, so `migrations.Files` gains its `//go:embed *.sql` directive.
   Test: after `sqlite.Open` on a temporary file, insert a session for an account ID that does not exist and an account with role `owner` directly with `Exec`; observe both fail.
   Missing: the inserts succeed.
4. `CreateAccount` then `AccountByEmail` and `AccountByID` return the account with every field equal, created at to the second.
   Test: round trip one account; compare all fields.
   Missing: a field comes back empty.
5. `CreateAccount` with an email already stored returns `accounts.ErrEmailTaken`, decided by the unique constraint, not by a prior read. Two concurrent creates with one email: exactly one succeeds, the other gets `accounts.ErrEmailTaken`.
   Test: sequential duplicate; then two goroutines started together, results collected under a 10 s limit.
   Missing: a raw driver error comes back.
6. `AccountByEmail` and `AccountByID` for an unknown value return `accounts.ErrAccountNotFound`.
   Test: rows for each; observe the error with `errors.Is`.
7. `EmailsByID` returns a map holding exactly the requested accounts that exist; an empty list returns an empty map without a query; the IDs reach SQL only as bound parameters, never joined into the query text.
   Test: three accounts stored, ask for two plus one unknown ID, and a row with an ID holding `'` and `)`; observe exactly the two emails and no error.
   Missing: the quote row breaks the query.
8. `CreateSession`, `SessionByTokenHash`, `DeleteSession`: round trip all fields; an unknown hash returns `accounts.ErrSessionNotFound`; deleting one session leaves another of the same account; deleting an unknown hash returns nil.
   Test: one row per case.
9. `RecordSignInAttempt` runs in one write transaction: it passes `Allow` the failure times of that email at or after `Since`, and nothing of other emails; when `Allow` returns an error it writes nothing and returns that error; otherwise it records one failure at `At`. Ten concurrent attempts whose `Allow` refuses at 5 or more failures leave exactly 5 rows, and exactly 5 calls return the refusal.
   Test: stored failures before and after `Since` and for another email, observe what `Allow` receives; a refusing `Allow`, observe no new row; then the ten goroutines under a 10 s limit, count rows and refusals.
   Missing: reading outside the transaction lets more than 5 through.
10. `ClearSignInFailures` deletes that email's failures only.
    Test: failures for two emails; clear one; observe the other's remain.
11. A database held locked by another writer past the busy timeout makes a store write return `accounts.ErrStorageBusy`.
    Test: as Must 2's busy row, calling `CreateAccount`; observe `accounts.ErrStorageBusy` with `errors.Is`.
    Missing: the raw driver busy error comes back.
12. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/accounts/... ./infrastructure/sqlite/... ./services/accounts/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's code files (never `ARCHITECTURE.md` or `backlog/`).

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. The user approved the two `ARCHITECTURE.md` changes in Must 1. `ARCHITECTURE.md` (Storage, Accounts) holds the rules. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `coding-practices\references\areas\backend\what-breaks.md` (A Store, A Duty Owed On Every Exit, Text Built For Another Parser) and `coding-practices\references\areas\backend\schema-and-migrations.md`.

Change map:
- Responsibility: `infrastructure/sqlite/` gains `errors.go` with `IsUniqueViolation` and `IsBusy`, the only code that knows the driver's error codes. `repositories/accounts/` (module in `ARCHITECTURE.md`) owns SQL and row mapping for the three tables; `migrations/` gains the migration file. Files: `store.go` (`Store`, `New`, `storeError`, `rollbackUnlessCommitted`), `accounts.go`, `sessions.go`, `failures.go`.
- Dependency: `accounts store -> accounts, sqlite`, as Must 1 lists. No store imports another store.
- Boundary: rows become `accounts` types here; instants are stored as Unix seconds in UTC and read back as `time.Time` in UTC; driver errors become `accounts` errors here, through the two `sqlite` checks, and never leave the package raw.
- Seam: `accountsrepo.New(db)` and its methods, on a temporary file opened with `sqlite.Open`; the two checks through real driver errors in `infrastructure/sqlite` tests.
- Reuse: the `accounts.Store` interface (`services/accounts/store.go`), `accounts.Account`, `accounts.Session`, `accounts.SignInAttempt`, `accounts.Email`, `accounts.AccountID`, `accounts.TokenHash`, `accounts.PasswordHash`, and `ErrEmailTaken`, `ErrAccountNotFound`, `ErrSessionNotFound`, `ErrStorageBusy` (`services/accounts/errors.go`); `sqlite.Open` (`infrastructure/sqlite/open.go`); `database/sql` transactions, which take the write lock at begin. The driver's error type and its result codes are in the `modernc.org/sqlite` source; find them there.

Function plan, in fill order:

```go
func IsUniqueViolation(err error) bool
func IsBusy(err error) bool

type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store

func (s *Store) RecordSignInAttempt(ctx context.Context, attempt accounts.SignInAttempt) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	failures, err := failuresSince(ctx, tx, attempt.Email, attempt.Since)
	if err != nil {
		return err
	}
	if err := attempt.Allow(failures); err != nil {
		return err
	}
	if err := insertFailure(ctx, tx, attempt.Email, attempt.At); err != nil {
		return err
	}
	return storeError(tx.Commit())
}
```

- `storeError(err error) error`: nil stays nil; `sqlite.IsUniqueViolation` becomes `accounts.ErrEmailTaken`; `sqlite.IsBusy` becomes `accounts.ErrStorageBusy`; anything else is wrapped with context and returned.
- `rollbackUnlessCommitted(tx *sql.Tx, err *error)`: rolls back when `*err` is not nil, joining a rollback failure into `*err`.
- `failuresSince(ctx context.Context, tx *sql.Tx, email accounts.Email, since time.Time) ([]time.Time, error)` and `insertFailure(ctx context.Context, tx *sql.Tx, email accounts.Email, at time.Time) error`, each passing its errors through `storeError`.
- Every other `accounts.Store` method on `*Store`, each one statement, `sql.ErrNoRows` becoming the matching not found error.

The directory is `repositories/accounts` with package name `accounts`, imported as `accountsrepo`, per the Go branch rule "A context has one package in each layer, and they share a name. Import each under an alias that names the layer." Add `var _ accounts.Store = (*Store)(nil)`. Tests: one positive and one negative file per area (driver error checks, accounts, sessions, sign-in failures).

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Name the driver error codes the two checks use and where in the driver you found them. Give the commit hash and the output of `git verify-commit HEAD`.
