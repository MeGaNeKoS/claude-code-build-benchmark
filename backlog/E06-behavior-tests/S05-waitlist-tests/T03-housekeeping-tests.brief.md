# Brief: E06/S05/T03 Housekeeping tests

## Must

1. Each test below is in `tests/housekeeping/`, in `housekeeping_positive_test.go` and `housekeeping_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/housekeeping/...` and in one `go test -race ./tests/housekeeping/...` run before the report. Cases differing only in input and expected result are rows of one test.
2. The job under test is the program's own: `Instance.Program.Housekeeping.Run(ctx)` started in a goroutine with a context the test cancels, which is the call `cmd/roombooking` makes through `startHousekeeping`. The harness clock is its clock and its timer (`app.Clock`), so `Clock.Durations` holds each wait the job asked for and `Clock.FireTimer` ends one. A test waits for a run by its log line `housekeeping run finished` (or for the timer request) under a limit that fails the test, never for a fixed time; the goroutine has returned before the test ends. Helpers for this and for reading rows live in `tests/harness`.

The default clock is Monday 2027-01-04 08:00 Berlin. State is built through the API first, then the clock is moved, then the job is started, unless a Must says otherwise. Sessions last 24 hours on the stand-in clock, so a test that moves the clock past that signs in again.

### Tests

3. Startup run expires started waiting entries.
   Test: Hall and Shop capacity 1, open 8 to 18; B fills Hall at tuesday 10:00 and 11:00; A waits for both. With the clock moved to exactly tuesday 10:00 the job starts: before any timer fires, A's 10:00 entry reads `expired` with `ended_at` equal to the clock, the 11:00 entry is `waiting` and still in A's `GET /me/waitlist`; the run's log line has `expired_entries` 1.
   Missing: without the startup run both stay `waiting` until a timer fires; `slot_start < now` instead of `<=` leaves 10:00 waiting.
4. Promoted and skipped entries stay ended.
   Test: before the clock moves, W1 and W2 wait for Hall tuesday 10:00, W1 books Shop at 10:00, B cancels Hall at 10:00 (W1 `skipped`, W2 `promoted`). With the clock at tuesday 10:00 the job runs: both read as before with their original `ended_at`, and `expired_entries` is 0 for them.
   Missing: an expiry statement without the `status = 'waiting'` filter turns both into `expired`.
5. Run at the next boundary.
   Test: the job starts at the default clock; the first wait asked is 1 hour. A waits for a full Hall slot at 09:00; the clock is advanced 1 hour and the first timer fired: a second run logs `expired_entries` 1, the entry reads `expired`, and the next wait asked is 1 hour again.
   Missing: a job that runs only once leaves the entry `waiting`; a job without a timer asks for no wait.
6. Expired sessions deleted.
   Test: A signs in at the default clock (token T1), B one hour later (token T2). With the clock at exactly 24 hours after T1 the job starts: the `sessions` row of T1 is gone (looked up by the SHA-256 of T1) and T2's remains; T1 is 401 and T2 is 200 on `GET /me/bookings`; `deleted_sessions` is 1.
   Missing: without the step T1's row remains; `expires_at < now` keeps it at the exact instant.
7. Stale sign in failures deleted.
   Test: at the default clock, 3 failed sign ins for `a@example.test`; at 10 minutes later, 2 for `b@example.test`. With the clock at 15 minutes after the first ones the job starts: `sign_in_failures` holds no row for a and 2 for b; `deleted_failures` is 3. Then a fails 5 times more and its sixth attempt is refused as the sign in limit refuses it, while b's limit still counts its 2: b fails 3 more times with 401 and its next attempt is refused.
   Missing: without the step a keeps 3 rows; a cutoff of `failed_at < now-15m` keeps a's rows at exactly 15 minutes.
8. Repeated run changes nothing.
   Test: after Must 3's run, the next timer is fired without moving the clock: the run logs `expired_entries`, `deleted_sessions` and `deleted_failures` all 0, and the rows of `waitlist_entries`, `sessions` and `sign_in_failures` are identical to before it.
   Missing: a non idempotent step moves `ended_at` or counts again.
9. Waits to the boundary, rows: the job started with the clock at 08:00:00 asks 1h; at 08:20:30 asks 39m30s; at 2027-03-28T01:30+01:00 asks 30m (the boundary is 03:00+02:00); at 2027-10-31T02:30+02:00 asks 30m (the boundary is 02:00+01:00); at 2027-10-31T02:30+01:00 asks 30m.
   Missing: adding a local hour with `time.Date` arithmetic gives 1h30m or 0 on the DST rows; a boundary not strictly after now asks 0 at 08:00.
10. Stops on cancel.
    Test: with the job waiting on its timer, the context is cancelled: `Run` returns within a limit, the log holds `housekeeping job stopped`, and no further run line is logged.
    Missing: a loop not selecting on the context never returns and the test fails at its limit.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S05-waitlist-tests/T03-housekeeping-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules are in `backlog/E03-scheduling/S03-waitlist/T03-housekeeping.brief.md`; the job is `server/jobs/housekeeping.go`. The shutdown path of the binary and a failing step are not covered here. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
