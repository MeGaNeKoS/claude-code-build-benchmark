# Brief: E05/S03/T01 Expiry operations

## Must

1. `booking.Service.ExpireStartedEntries(ctx) error` ends every `waiting` entry whose start is at or before `Deps.Now()` as `expired`, `EndedAt` the clock's instant, through `endEntry`, in one write transaction. Entries starting later stay `waiting`; entries already ended keep their state.
   Test (service, fake store): entries starting an hour ago, exactly now, and one second after now, all `waiting`, plus a `withdrawn` one an hour ago; after the run the first two are `expired`, the third `waiting`, the withdrawn one unchanged.
   Missing: the placeholder ends nothing.
2. A second run with the same clock changes nothing.
   Test: run twice; the second run's decision receives no entries and the stored entries are equal before and after it.
3. `accounts.Service.PurgeStale(ctx) error` deletes, in one write transaction, every session that `Authenticate` would refuse as expired at `Deps.Now()` (a session expiring exactly now included) and every sign in failure older than the sign in window at `Deps.Now()` (a failure exactly 15 minutes old is deleted, one a second younger is kept). Sessions still live and recent failures are kept. The failure cut off comes from `signInWindow`.
   Test (service, fake store): sessions expiring an hour ago, exactly now, and one second after now; failures 16 minutes, exactly 15 minutes, and 14 minutes 59 seconds old; after the purge the session one second ahead and the 14:59 failure remain; a second purge changes nothing; the live session still authenticates.
   Missing: the placeholder deletes nothing.
4. The booking store's `ExpireEntries(ctx context.Context, expiry booking.EntryExpiry) error` loads, in one write transaction, every `waiting` entry with start at or before `StartedBy`, calls `Decide`, and writes the returned entries' state and ended at; on an error nothing is written.
   Test (store, real SQLite): the Must 1 rows; plus a `Decide` returning an error leaves every entry `waiting`; a second run changes nothing.
5. The accounts store's `PurgeStale(ctx context.Context, cutoffs accounts.PurgeCutoffs) error` deletes sessions whose expiry is at or before `SessionsExpiredBy` and failures whose time is at or before `FailuresAtOrBefore`, in one transaction, both or neither.
   Test (store, real SQLite): the Must 3 rows, observed by counting rows with direct queries.
6. A busy database makes both store operations return their package's storage busy error (`booking.ErrStorageBusy`, `accounts.ErrStorageBusy`).
   Test: the busy holder of each store's tests, one row each, under a 15 s limit, rolled back on every exit.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist: Expiry) holds the rule: "Expiry: at each top of the hour and once at startup, every waiting entry whose slot has started ends as `expired`. The same run deletes expired sessions and sign-in failures older than 15 minutes. Running it twice does no harm." The schedule that runs these is the next task.

Change map:
- Responsibility: `services/booking/` gains a new `expiry.go` (`EntryExpiry{StartedBy time.Time; Decide func(entries []WaitingEntry) ([]WaitingEntry, error)}`, `ExpireStartedEntries`, `expiredEntries`); `store.go` gains `ExpireEntries`. `repositories/booking/waitlist.go` (or a new `expiry.go` there if `waitlist.go` would pass 1000 lines) gains `ExpireEntries`. `services/accounts/` gains `PurgeCutoffs{SessionsExpiredBy, FailuresAtOrBefore time.Time}` and `PurgeStale` beside the session and throttle rules they read (a new `purge.go`); `store.go` gains `PurgeStale`. `repositories/accounts/` gains `PurgeStale`.
- Dependency: none new.
- Seam: `booking.Service` and `accounts.Service` with their fake stores; each store on a temporary SQLite file.
- Reuse: `endEntry`, `WaitingEntry`, `EntryExpired`, `scanWaitingEntry`, `endEntries`, `collectRows`, `rollbackUnlessCommitted`, `storeError` (booking); `signInWindow`, `liveSession`'s expiry comparison, the accounts store's transaction and error helpers (accounts); each package's busy holder test helper.

Function plan, in fill order:

```go
func (s *Service) ExpireStartedEntries(ctx context.Context) error {
	now := s.now()
	decide := func(entries []WaitingEntry) ([]WaitingEntry, error) {
		return expiredEntries(entries, now)
	}
	return s.store.ExpireEntries(ctx, EntryExpiry{StartedBy: now, Decide: decide})
}

func (s *Service) PurgeStale(ctx context.Context) error {
	return s.store.PurgeStale(ctx, purgeCutoffs(s.now()))
}
```

- `expiredEntries(entries []WaitingEntry, at time.Time) ([]WaitingEntry, error)`: each through `endEntry` to `EntryExpired`.
- `purgeCutoffs(now time.Time) PurgeCutoffs`: `SessionsExpiredBy` now, `FailuresAtOrBefore` now minus `signInWindow`.

Tests: positive and negative files for expiry in `services/booking` and `repositories/booking`, and for the purge in `services/accounts` and `repositories/accounts`; extend each fake store.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
