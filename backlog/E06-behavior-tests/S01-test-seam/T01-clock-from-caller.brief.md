# Brief: E06/S01/T01 The program takes its clock and job timer from its caller

## Must

1. `app` exports `type Clock struct { Now func() time.Time; After func(time.Duration) <-chan time.Time }`, and `app.Build(ctx context.Context, cfg config.Config, logger *slog.Logger, clock Clock) (*Program, error)` uses `clock.Now` for the accounts service, the scheduling service and `rest.Dependencies`, and `clock.Now` and `clock.After` for the housekeeping job. No function in `app` calls `time.Now` or `time.After` (shown with `rg`).
2. `cmd/roombooking` passes `app.Clock{Now: time.Now, After: time.After}`.
3. On the built binary: it starts, logs its startup housekeeping run, a booking made through `POST /bookings` has `created_at` at the current time, and an interrupt (as E01/S01/T02 showed it) stops it with exit 0.
4. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S01-test-seam/T01-clock-from-caller.md`. This is the seam the behavior tests of E06 build the program through; write no test in this task. Change only `app/app.go` and `cmd/roombooking/main.go`. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number with the command or request and what came back. The commit hash.
