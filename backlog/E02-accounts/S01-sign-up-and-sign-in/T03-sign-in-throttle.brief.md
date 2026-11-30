# Brief: E02/S01/T03 Sign in throttle

Read `ARCHITECTURE.md` first (its Sign in throttle default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. See each new test fail before its code exists, and say so in the report.

## Must

1. After 5 failed sign ins for one email within 15 minutes, the next sign in for that email, with the correct password too, answers 429 `too_many_attempts` with a `Retry-After` header: the whole seconds, rounded up, until the oldest of those 5 failures is 15 minutes old.
   Test: `tests/accounts/sign_in_throttle_negative_test.go`, sign up, 5 wrong passwords at t0, t0 + 1 min, ..., t0 + 4 min on the test clock, then the correct password at t0 + 4 min, observing 429, the code, and `Retry-After` equal to 660 (the first failure leaves the window at t0 + 15 min, 11 minutes later). Missing: 201.
2. Moving the clock until the oldest of those failures is exactly 15 minutes old lets the correct password sign in (201).
   Test: `tests/accounts/sign_in_throttle_positive_test.go`, the setup of Must 1, the clock moved to t0 + 15 min, observing 201; and one second earlier observing 429. Missing: the first case answers 429 forever, or the second answers 201.
3. Failures spread so that no 15 minute window holds 5 never block: 5 failures 4 minutes apart (the first is 16 minutes old at the sixth attempt) then the correct password answers 201.
   Test: positive file. Missing: 429.
4. An unknown email is counted and blocked the same way: 5 failures then a sixth answer 401 five times, then 429 with the same body shape as for a registered email.
   Test: negative file, a row comparing the blocked body for a registered and an unknown email. Missing: the unknown email answers 401 a sixth time.
5. A successful sign in clears that email's failures: 4 failures, a success, then 4 more failures, then the correct password answers 201.
   Test: positive file. Missing: 429 at the end.
6. Failures for one email never block another: 5 failures for A, then B's correct password answers 201.
   Test: positive file. Missing: 429 for B.
7. Failures survive a restart: 5 failures, then a new program built on the same database file and clock answers 429.
   Test: negative file, using the harness to build a second program over the first one's database file. Missing: 201.
8. An attempt refused with 429 does not run a password hash and is not itself recorded as a failure.
   Test: negative file, two tests. Recording: 5 failures, then a sixth attempt answering 429, then the failure rows for that email read from the database file number exactly 5. Missing: 6 rows. Hashing: time one wrong password sign in answering 401 and one blocked attempt answering 429, both through the route, observing the 429 takes less than half the wall time of the 401 (the same approach as T02's unknown email timing test). Missing: with the throttle checked after verification, both take one hash's time and the test fails.
9. Failure rows older than 15 minutes for an email are deleted when that email next records a failure.
   Test: positive file, reading the table after the sequence of Must 3, observing no row older than 15 minutes on the test clock. Missing: all five rows remain.
10. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/accounts/throttle.go`: the throttle rule as a pure function over failure times, its constants, and `ErrTooManyAttempts` carrying the retry time.
- `services/accounts/session.go`: `SignIn` checks the throttle first and records or clears failures.
- `repositories/accounts/sign_in_failures.go`: the failure queries.
- `migrations/00004_sign_in_failures.sql`, with a down step.
- `server/rest/problems.go`: `tooManyAttempts` 429 and its mapping, setting `Retry-After`.

Dependency: no new edge.

Boundary: `*accounts.TooManyAttemptsError` -> 429 problem with `Retry-After` (rest).

Seam: `POST /v1/sessions` through `testapp.New`, the clock moved through the harness; a second program on the same file through the harness.

Reuse: `SignIn`, `ParseEmail`, the `Store` interface, `accountsrepo.Store`, `toProblem`, `writeProblem`, `testapp.New`, its clock and database path. `math.Ceil` or integer arithmetic on `time.Duration` for the seconds.

### Schema

`sign_in_failures`: `id INTEGER PRIMARY KEY`, `email TEXT NOT NULL` (the normalized email, or the trimmed lowercased text when it fails the email rule), `failed_at INTEGER NOT NULL` (Unix seconds). Index on `(email, failed_at)`. A handful of rows per email.

### Function plan

Top, `SignIn` becomes: normalize the email key (`ParseEmail`, and on failure the trimmed lowercased raw text); `store.RecentSignInFailures(ctx, key, now minus throttleWindow)`; `checkThrottle(failures, now)`, on refusal return the error without hashing; then the T02 sequence; on any `ErrInvalidCredentials` outcome `store.RecordSignInFailure(ctx, key, now)` (which also deletes that key's rows older than the window); on success `store.ClearSignInFailures(ctx, key)` before creating the session.

`services/accounts/throttle.go`
- `const throttleWindow = 15 * time.Minute`; `const throttleMaxFailures = 5`.
- `type TooManyAttemptsError struct { RetryAfter time.Duration }` implementing `error`.
- `func checkThrottle(failures []time.Time, now time.Time) error`: nil when fewer than `throttleMaxFailures` failures are newer than `now - throttleWindow`; otherwise `*TooManyAttemptsError` whose `RetryAfter` is the time until the oldest of the newest five leaves the window. A failure exactly `throttleWindow` old no longer counts.
- Table test beside the code, `throttle_test.go`, covering 0, 4, 5, and 6 failures, the boundary of exactly 15 minutes, and the retry duration.

`Store` gains `RecentSignInFailures(ctx, key string, since time.Time) ([]time.Time, error)`, `RecordSignInFailure(ctx, key string, at time.Time) error` (insert and prune in one transaction), `ClearSignInFailures(ctx, key string) error`.

Quoted from the user: "Limit failed sign ins: 5 failures for one email in 15 minutes, then refused until the window passes."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and that it failed before its code. List the files created or changed. Give the final output of the commands in Must 10.
