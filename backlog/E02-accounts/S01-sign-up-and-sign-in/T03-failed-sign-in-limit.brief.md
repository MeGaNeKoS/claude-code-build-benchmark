# Brief: E02/S01/T03 Failed sign in limit

## Must

1. Migration `00003_sign_in_failures.sql` creates `sign_in_failures(id INTEGER PRIMARY KEY, email TEXT NOT NULL, failed_at INTEGER NOT NULL)` and an index on `(email, failed_at)`; its down step drops both. `email` holds the normalized email and has no foreign key, since emails with no account are recorded too.
2. Each sign in attempt with a parseable email records one row for that email before the password is checked, in one statement that inserts only while that email has fewer than 5 rows with `failed_at` in the last 15 minutes. When the statement inserts nothing, the answer is 429 `sign_in_locked` and no password derivation runs. With 10 concurrent wrong attempts for one email on a fresh window, at most 5 rows are recorded and at most 5 get 401.
3. A successful sign in deletes every row of that email, so the row of the attempt itself does not count. A failed one keeps its row.
4. After 5 failed sign ins for one email within 15 minutes, the 6th, with the right password too, answers 429 `sign_in_locked`. The lock lifts once the oldest of the 5 is more than 15 minutes old: shown with a stand in clock in a scratch entry in an ignored folder (deleted afterwards), at 14 min 59 s after the first failure locked, at 15 min 1 s allowed.
5. An email with no account is limited the same way and gets the same 401 and 429 bodies as one with an account. An email that does not parse records nothing and answers 401 `invalid_credentials` as now.
6. Failures for one email do not lock another email. The count survives a restart of the service (shown by locking, restarting, and getting 429 again).
7. A locked attempt is not recorded: under a steady stream of attempts, the lock still lifts 15 minutes after the oldest recorded failure.
8. The limit (5) and the window (15 minutes) are named constants in `services/accounts`, beside the rule; the store receives them as values and holds no number of its own.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Failed sign in limit). No tests: the user asked for none.

Quoted from the user: "Limit failed sign ins: 5 failures for one email in 15 minutes, then refused until the window passes." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/accounts`: the limit rule and its place in sign in. `repositories/accounts`: the guarded insert and the delete. `migrations`: the table. `server/rest`: the 429 code and its mapping.
- **Dependency.** No new edge.
- **Boundary.** Times as UTC unix seconds in the store; the window start is computed in the service and passed in.
- **Seam.** `POST /sessions` on the running binary.
- **Reuse.** `Service.SignIn`, `rejectUnknownAccount`, `startSession` (`services/accounts/service.go`), the `Store` interface (`services/accounts/service.go`), `ParseEmail`, the accounts `Store` (`repositories/accounts/store.go`), `toAppError` and the `ProblemCode` values (`server/rest/problems.go`).

### Function plan

`services/accounts/`

```go
// signinlimit.go
const maxFailedSignIns = 5
const failedSignInWindow = 15 * time.Minute
var ErrSignInLocked = errors.New("sign in locked")          // in errors.go
type SignInAttempt struct {
	Email       Email
	At          time.Time
	WindowStart time.Time   // At minus failedSignInWindow; rows with failed_at after it count
	Limit       int
}
func newSignInAttempt(email Email, now time.Time) SignInAttempt

// Store gains:
//   RecordSignInAttempt(ctx, attempt SignInAttempt) (recorded bool, err error)
//       one INSERT ... SELECT ... WHERE (count of rows for the email after WindowStart) < Limit
//   ClearSignInFailures(ctx, email Email) error

func (s *Service) SignIn(ctx context.Context, input SignInInput) (Session, error)
//   email, err := ParseEmail(input.Email)                               -> ErrInvalidCredentials
//   recorded, err := s.store.RecordSignInAttempt(ctx, newSignInAttempt(email, s.now()))
//   !recorded                                                            -> ErrSignInLocked
//   accountID, err := s.checkCredentials(ctx, email, input.Password)    -> ErrInvalidCredentials (row stays)
//   s.store.ClearSignInFailures(ctx, email)
//   return s.startSession(ctx, accountID)

func (s *Service) checkCredentials(ctx context.Context, email Email, password string) (AccountID, error)
//   the current lookup, dummy derivation for an unknown account, and verify, moved here unchanged
```

`repositories/accounts/store.go`: the two methods.

`server/rest/problems.go`: `SignInLocked` (429, `sign_in_locked`, detail naming that too many failed sign ins were made and to try later, without the email); `toAppError` maps `accounts.ErrSignInLocked`.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request or command and what came back: the 6th attempt's 429 body, the stand in clock run at both instants, the 10 concurrent attempts result with the row count, the restart run, the other email run. The commit hash.
