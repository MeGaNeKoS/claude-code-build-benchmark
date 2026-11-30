# Brief: E05/S03/T02 Hourly schedule

## Must

1. `schedule.Run(ctx, deps)` runs every job once at start, in the order given, before its first wait.
   Test (fake clock, fake jobs): two jobs; before any timer fires, each was called once, first before second.
   Missing: the placeholder returns without calling a job.
2. After each round, `Run` waits on a timer from `Deps.Clock` for the time until the next top of the hour in `Deps.Location`, that is the first instant after the clock's current time whose local minute, second, and nanosecond are zero; when the timer fires it runs every job again.
   Test: rows of (zone, now, wanted wait) through `Run` observing the duration the fake clock was asked for: Berlin 10:20:00 gives 40 min; Berlin exactly 10:00:00 gives 60 min; `Asia/Kolkata` 10:20 local gives 40 min; Berlin on 2026-10-25 at 02:30 CEST gives 30 min (next is 02:00 CET, the repeated hour); Berlin on 2026-03-29 at 01:30 CET gives 30 min (next is 03:00 CEST). Then firing the timer once (clock moved to that instant) calls each job a second time and asks for a wait of 60 min.
   Missing: no wait asked for, or the second round never runs.
3. A job returning an error is logged at error level with the job's name under `job` and the error under `error`, and the round goes on to the next job; later rounds run as normal.
   Test: the first job fails in round one and succeeds in round two; the second job runs in both rounds; the log holds exactly one error record with that job's name and cause.
4. Each finished job is logged at debug level with its name under `job`.
   Test: in the Must 1 run, a debug record per job.
5. When `ctx` ends during the wait, `Run` returns; it never starts a round after `ctx` ended. Jobs receive `ctx`.
   Test: cancel while waiting; `Run` returns within a 5 s limit and the jobs' call counts stay at one.
   Missing: `Run` never returns.
6. `cmd/server` starts the schedule alongside the HTTP server with two jobs, `expire waiting entries` (`booking.Service.ExpireStartedEntries`) and `purge stale sign in records` (`accounts.Service.PurgeStale`), on `time.Now` and the configured zone. On shutdown, the schedule's context ends together with the HTTP shutdown, `run` waits for `Run` to return, and only then the database closes. If the HTTP server stops on an error, the schedule stops too.
   Test: the binary test with `ROOMBOOKING_LOG_LEVEL=debug` sees a debug record for each of the two jobs after start, no error record from the schedule, then exits 0 on interrupt within the existing limit.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. This task depends on E05/S03/T01 (`ExpireStartedEntries`, `PurgeStale`), which must be committed first. `ARCHITECTURE.md` holds the rule: "Expiry: at each top of the hour and once at startup, every waiting entry whose slot has started ends as `expired`. The same run deletes expired sessions and sign-in failures older than 15 minutes. Running it twice does no harm." The schedule module "runs the hourly jobs at each top of the hour and once at startup" and is tested through "`schedule.Run` with a fake clock and fake jobs". Allowed edge: `cmd -> schedule`. The schedule imports neither `services` nor `repositories`.

Change map:
- Responsibility: new package `server/schedule/`, file `schedule.go`, owning when jobs run. `cmd/server/main.go` gains the wiring; `serve.go` or `main.go` owns stopping it on the shutdown path.
- Dependency: `cmd -> schedule` only.
- Seam: `schedule.Run` with a fake `Clock` and fake jobs; the cmd binary test.
- Reuse: the binary test helpers in `cmd/server` (`startServer`, `awaitLogLine`, `messageIs`, `levelIs`, `testEnvironment`, `sendInterrupt`); `log/slog` with a JSON or test handler for the log assertions; `newLogger`.

Function plan, in fill order:

```go
type Clock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

type Job struct {
	Name string
	Run  func(ctx context.Context) error
}

type Deps struct {
	Clock    Clock
	Location *time.Location
	Logger   *slog.Logger
	Jobs     []Job
}

func Run(ctx context.Context, deps Deps) {
	for {
		runJobs(ctx, deps.Logger, deps.Jobs)
		wait := untilNextTopOfHour(deps.Clock.Now(), deps.Location)
		select {
		case <-ctx.Done():
			return
		case <-deps.Clock.After(wait):
		}
	}
}
```

- `runJobs(ctx context.Context, logger *slog.Logger, jobs []Job)`: each job in order; an error is logged and the loop goes on.
- `untilNextTopOfHour(now time.Time, location *time.Location) time.Duration`: Must 2's rule.
- A production `Clock` over `time.Now` and `time.After`, exported for `cmd` (for example `schedule.SystemClock{}`).
- In `cmd/server`: a context derived from the signal context, cancelled when `untilStopped` returns; a done signal that `run` waits on before the deferred database close.

Tests: `server/schedule/schedule_positive_test.go` and `schedule_negative_test.go`, with the fake clock in a test file; the cmd row in `cmd/server/binary_positive_test.go`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
