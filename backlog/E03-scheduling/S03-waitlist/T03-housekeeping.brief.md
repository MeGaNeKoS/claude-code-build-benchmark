# Brief: E03/S03/T03 Hourly housekeeping

## Must

1. At startup, and then at each local hour boundary in the system zone (the next instant after now whose local minute, second and fraction are zero), one run: waiting entries whose slot start is at or before now become `expired` with `ended_at` set to now; sessions whose `expires_at` is at or before now are deleted; sign in failures older than 15 minutes (the window the sign in limit uses) are deleted. Entries whose slot has not started stay `waiting`; sessions not expired and failures inside the window stay.
2. Each of the three steps is one SQL statement, as `ARCHITECTURE.md` (Housekeeping) states, so a run repeated changes nothing the second time and a run cut off between steps leaves each table correct. Shown by running twice and reading the affected counts.
3. Between runs the job waits on a timer until the next boundary, never in a loop that polls.
4. Each run logs one line with the counts of expired entries, deleted sessions and deleted failures. A step that fails is logged at error level with its cause; the other steps of that run still run; the job keeps going and runs again at the next boundary.
5. An interrupt or SIGTERM stops the job and the HTTP server on the same shutdown path, within `shutdownGrace`; the process exits 0. If the HTTP server stops with an error, the job is stopped too before the process exits.
6. Demonstrations, in a scratch entry in the ignored `bin/scratch` folder (deleted afterwards), with a stand in clock and a timer that fires at once: entries before and after a slot start (expired and still waiting), a session past expiry and one not, failures inside and outside 15 minutes, read back from the database; at least two consecutive runs at successive boundaries shown in the log; one run with a failing step (for example the database closed) logged with its cause and followed by the next run. The interrupt is shown on the real binary the same way E01/S01/T02 showed it, with the log lines of both the job and the server stopping.
7. The rule that a started slot ends its waiting entries, and the next boundary, belong to `services/scheduling`; the session and failure rules to `services/accounts`; `server/jobs` only schedules and logs. A clock and the timer arrive as parameters.
8. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Modules: jobs; Dependencies: jobs -> accounts, scheduling; Defaults: Housekeeping, Sessions). No tests: the user asked for none.

The expiry statement sets `status` and `ended_at` outside `WaitlistEntry.ended`; this is the one allowed exception, because the architecture document makes each housekeeping step a single statement. It sets only `expired`, only on rows in `waiting`, and the status value comes from the scheduling constant.

Quoted from the user: "A waitlist entry ends when the slot starts." "Shut down gracefully on an interrupt, with SIGTERM registered on the same path." "Limit failed sign ins: 5 failures for one email in 15 minutes, then refused until the window passes." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `server/jobs/housekeeping.go` (new module directory as the architecture lists): scheduling the runs and logging them. `services/scheduling/waitlist.go`: expiring started entries; `services/scheduling/slot.go`: the next slot boundary. `services/accounts`: deleting expired sessions and stale failures. `repositories/*`: the three statements. `app`: building the job. `cmd/roombooking`: starting and stopping it.
- **Dependency.** jobs -> accounts, scheduling (listed). app -> jobs (listed). cmd -> app. No other.
- **Boundary.** None new.
- **Seam.** The running binary: its startup run and its log.
- **Reuse.** `failedSignInWindow` (`services/accounts/signinlimit.go`), `isExpired` rule (`services/accounts/session.go`), `slotLength`, `SlotStart` (`services/scheduling/slot.go`), `WaitlistExpired` (`services/scheduling/waitlist.go`), `serveUntilStopped`, `stopServer`, `shutdownGrace` (`cmd/roombooking/main.go`), `Program`, `Build` (`app/app.go`).

### Function plan

```go
// services/scheduling
func (s *Service) NextSlotBoundary(after time.Time) time.Time      // the next local hour boundary strictly after `after`, in s.location
func (s *Service) ExpireStartedWaiting(ctx context.Context) (int64, error)
//   now := s.now(); return s.store.ExpireWaitingStartedBy(ctx, now, now)
// Store gains ExpireWaitingStartedBy(ctx, startedBy, endedAt time.Time) (int64, error)   // one UPDATE, waiting rows with slot_start <= startedBy

// services/accounts
func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error)       // store.DeleteSessionsExpiredBy(ctx, s.now())
func (s *Service) DeleteStaleSignInFailures(ctx context.Context) (int64, error)   // store.DeleteSignInFailuresBefore(ctx, s.now().Add(-failedSignInWindow))
// Store gains DeleteSessionsExpiredBy(ctx, at time.Time) (int64, error), DeleteSignInFailuresBefore(ctx, cutoff time.Time) (int64, error)

// server/jobs/housekeeping.go
type HousekeepingConfig struct {
	Accounts   *accounts.Service
	Scheduling *scheduling.Service
	Now        func() time.Time
	After      func(time.Duration) <-chan time.Time
	Logger     *slog.Logger
}
type Housekeeping struct{ ... }
func NewHousekeeping(config HousekeepingConfig) *Housekeeping
func (h *Housekeeping) Run(ctx context.Context)
//   h.runOnce(ctx)
//   loop: wait := h.scheduling.NextSlotBoundary(h.now()).Sub(h.now()); select ctx.Done -> return; <-h.after(wait) -> h.runOnce(ctx)
func (h *Housekeeping) runOnce(ctx context.Context)
//   each step called, its error logged with the step name and cause, then one summary line with the counts

// app/app.go: Program gains Housekeeping *jobs.Housekeeping, built with time.Now and time.After.

// cmd/roombooking/main.go
// run(): jobCtx, cancelJob := context.WithCancel(ctx); jobDone := startHousekeeping(jobCtx, program.Housekeeping)
//        serveUntilStopped(ctx, program.Server); cancelJob(); waitForJob(jobDone, shutdownGrace, logger)
func startHousekeeping(ctx context.Context, job *jobs.Housekeeping) <-chan struct{}
func waitForJob(done <-chan struct{}, limit time.Duration, logger *slog.Logger)    // logs when the limit passes first
```

A run cut short by shutdown (its context cancelled) is not a failed step to report at error level; log it as stopped.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with what came back: the rows before and after a run, the counts of a repeated run, the log lines of two successive runs and of a failed step followed by a run, the interrupt log and exit code. The commit hash.
