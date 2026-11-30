# Brief: E02/S01/T02 Accounts service

## Must

1. `ParseEmail` trims surrounding spaces, lowercases, and accepts only a bare address that `net/mail.ParseAddress` accepts and returns unchanged, at most 254 characters.
   Test: positive rows ` Ann@Example.COM ` gives `ann@example.com`, `a.b+c@d.example`; negative rows ``, `ann`, `Ann <ann@example.com>`, `ann@example.com (Ann)`, a 255 character address; observe the value or `ErrInvalidEmail`.
   Missing: the display name form is accepted, since `ParseAddress` accepts it.
2. `checkPasswordLength` accepts 12 to 128 Unicode code points, any characters.
   Test: rows of 11, 12, 128, 129 code points, and 12 code points made of multibyte characters (more than 12 bytes); observe accept or refuse.
   Missing: counting bytes refuses the multibyte row.
3. A password hash is PBKDF2 with HMAC SHA-256 from `crypto/pbkdf2`, a 16 byte salt from the injected random source, a 32 byte key, and the iteration count from `Deps.HashIterations`; the stored string records algorithm, iterations, salt, and key, and verification reads the iterations from it and compares in constant time.
   Test: hash with 1000 iterations, verify the right password (true), a wrong one (false), and a hash made with 2000 iterations verified by a service set to 1000 (true); a malformed stored string gives an error, not false.
   Missing: verification ignores the stored iterations.
4. `SignUp(ctx, email, password)` creates a `member` account with a random ID and the hashed password and returns it; it does not create a session. Invalid email and password length are reported together as one `*ValidationError` listing each field (`email` with code `invalid_email`, `password` with code `password_length`). A taken email returns `ErrEmailTaken` as the store reports it.
   Test: fake store; a valid sign up (observe the stored account, role member, hash verifies, no session); both fields bad (observe both listed); the store returning `ErrEmailTaken` (observe it).
   Missing: only the first field is reported.
5. `SignIn(ctx, email, password)` with the right password returns a token of 32 random bytes encoded base64url without padding, and stores a session holding only the token's SHA-256 hash, expiring 24 hours after the clock's now.
   Test: fake store and fixed clock; observe the token decodes to 32 bytes, the stored hash equals SHA-256 of the token, the stored hash differs from the token text, and expiry equals now plus 24 h.
   Missing: the raw token is stored.
6. A wrong password, an unknown email, and a malformed email all return `ErrInvalidCredentials`, and each runs exactly one password hash (an unknown or malformed email verifies against a dummy hash made at construction).
   Test: fake store and a counting hash hook visible only to tests in the package; observe the error and one hash per call.
   Missing: the unknown email returns without hashing.
7. Every sign in attempt for a well formed email is recorded as a failure before its password is checked, through the store's atomic attempt call; a successful sign in then clears the email's failures. The attempt is refused with `*SignInLockedError` when 5 or more failures for that email are younger than 15 minutes, and a refused attempt records nothing. `RetryAfter` is the time until fewer than 5 such failures remain, rounded up to a whole second.
   Test: `signInLock` table rows at a fixed now: 4 failures (allowed), 5 failures with the oldest 14 min 59 s old (locked, retry 1 s), 5 with the oldest exactly 15 min old (allowed), 6 failures (locked until the second oldest ages out); and `SignIn` through the fake store: 5 wrong passwords then the right one (observe `*SignInLockedError`), clock moved past the window then the right one (observe a token and the failures cleared).
   Missing: counting after the check lets parallel attempts through; the lock never ends.
8. At most `Deps.HashSlots` password hashes run at once. A caller waiting for a slot gets `ErrBusy` when its context ends or when it has waited the named 10 s hash wait limit, whichever comes first.
   Test: a service with 1 slot and a test hook holding that slot; call `SignIn` with a context cancelled after 50 ms; observe `ErrBusy` within 1 s.
   Missing: the call waits forever.
9. `Authenticate(ctx, token)` returns the `Caller` (account ID, email, role) for a live session. A token not of the expected encoded length, an unknown token, and a session at or past its expiry return `ErrUnauthenticated`; a token of the wrong length never reaches the store.
   Test: rows for live (observe the caller), expiry exactly now (refused), expiry one second after now (accepted), unknown, `"abc"` (observe no store call).
   Missing: an expired session authenticates.
10. `SignOut(ctx, token)` deletes the session of that token only.
    Test: two sessions of one account; sign out one; observe it no longer authenticates and the other does.
    Missing: both or neither still authenticate.
11. `EmailsByID(ctx, ids)` returns the email of each account in `ids`, as the store answers.
    Test: fake store with three accounts; ask for two; observe exactly those two.
12. Every product error is exported from `errors.go` of this package; no store, driver, or HTTP type appears in the package's API. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./services/accounts/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Accounts) holds the rules. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `coding-practices\references\areas\backend\what-breaks.md` (A Server That Accepts Requests: costly requests, hidden records).

Change map:
- Responsibility: `services/accounts/` (module in `ARCHITECTURE.md`) owns accounts, the email and password rules, hashing, tokens, sessions, and the throttle rule. Files: `account.go` (`AccountID`, `Email`, `ParseEmail`, `Role`, `Account`, `Caller`, `checkPasswordLength`), `password.go` (`PasswordHash`, hashing, verifying, hash slots), `token.go` (`Token`, `TokenHash`, `newToken`, `hashToken`), `throttle.go` (`signInLock` and its constants), `service.go` (`Deps`, `Service`, `NewService`, operations), `store.go` (`Store`, `Session`), `errors.go`.
- Dependency: accounts imports nothing in the project. The accounts store (T01) and rest (T03) will import it.
- Boundary: raw email text and passwords enter through `SignUp` and `SignIn` and leave this package only as `Email` and `PasswordHash`; a raw token leaves only as the return of `SignIn`.
- Seam: `Service` with a hand written fake `Store` in a test file, a fixed clock, a deterministic random source, and `HashIterations` 1000 for speed; rule functions by table tests.
- Reuse: `crypto/pbkdf2`, `crypto/sha256`, `crypto/subtle`, `encoding/base64` (`RawURLEncoding`), `net/mail`, `unicode/utf8`. Nothing in the project yet.

Function plan, in fill order:

```go
type Deps struct {
	Store          Store
	Now            func() time.Time
	Random         io.Reader
	HashIterations int
	HashSlots      int
}

const ProductionHashIterations = 600_000

func NewService(deps Deps) (*Service, error)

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
}

type SignInAttempt struct {
	Email Email
	At    time.Time
	Since time.Time
	Allow func(failures []time.Time) error
}

func (s *Service) SignIn(ctx context.Context, emailText, password string) (Token, error) {
	email, err := ParseEmail(emailText)
	if err != nil {
		return "", s.refuseAfterDummyHash(ctx, password)
	}
	now := s.now()
	if err := s.store.RecordSignInAttempt(ctx, s.signInAttempt(email, now)); err != nil {
		return "", err
	}
	account, err := s.accountForSignIn(ctx, email, password)
	if err != nil {
		return "", err
	}
	if err := s.store.ClearSignInFailures(ctx, email); err != nil {
		return "", err
	}
	return s.startSession(ctx, account.ID, now)
}

func (s *Service) SignUp(ctx context.Context, emailText, password string) (Account, error)
func (s *Service) Authenticate(ctx context.Context, token Token) (Caller, error)
func (s *Service) SignOut(ctx context.Context, token Token) error
func (s *Service) EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error)
```

- `RecordSignInAttempt` contract, which the store task implements: in one write transaction, load the email's failure times at or after `Since`, call `Allow`; if it returns an error, write nothing and return that error; otherwise record a failure at `At`.
- `signInAttempt(email Email, now time.Time) SignInAttempt`: `Since` is now minus the 15 min window; `Allow` calls `signInLock`.
- `signInLock(failures []time.Time, now time.Time) error`: compute; nil or `*SignInLockedError{RetryAfter}`. Failures exactly 15 min old do not count.
- `accountForSignIn(ctx context.Context, email Email, password string) (Account, error)`: the account when the password verifies; `ErrInvalidCredentials` for a wrong password, and for `ErrAccountNotFound` after one dummy verification; other store errors pass through.
- `refuseAfterDummyHash(ctx context.Context, password string) error`: one dummy verification, then `ErrInvalidCredentials` (or `ErrBusy`).
- `startSession(ctx context.Context, id AccountID, now time.Time) (Token, error)`: new token, store its hash with expiry now plus 24 h, return the token.
- `hashPassword(ctx context.Context, password string) (PasswordHash, error)` and `verifyPassword(ctx context.Context, stored PasswordHash, password string) (bool, error)`: each takes a hash slot first (Must 8).
- Errors: `ErrInvalidEmail`, `ErrEmailTaken`, `ErrAccountNotFound`, `ErrSessionNotFound`, `ErrInvalidCredentials`, `ErrUnauthenticated`, `ErrBusy`, `ErrStorageBusy` (the store returns it when the database stays locked past its busy timeout; the service passes it through), `*ValidationError{Fields []FieldProblem}` with `FieldProblem{Field, Code string}`, `*SignInLockedError{RetryAfter time.Duration}`. The store returns `ErrEmailTaken`, `ErrAccountNotFound`, `ErrSessionNotFound` for those cases.

The window, the failure limit, the session lifetime, the token size, salt and key sizes, the password bounds, and the hash wait limit are named constants beside the rule that owns each. Test files: one positive and one negative file per area (email, password, sign up, sign in and throttle, sessions); the fake store lives in a test file.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Hash passwords with PBKDF2 from the standard library, password length 12 to 128." "Limit failed sign ins: 5 failures for one email in 15 minutes, then refused until the window passes." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
