# Brief: E05/S01/T02 Waitlist store, part 1 of 2: table, join, withdraw, list

## Must

1. A goose migration creates `waiting_entries`: ID primary key, room ID referencing `rooms`, account ID referencing `accounts`, slot start, joined at, and ended at (nullable) as Unix seconds, state limited by a check to `waiting`, `promoted`, `withdrawn`, `dropped`, `expired`; a partial unique index on account ID, room ID, and slot start over `waiting` rows; an index on room ID and slot start.
   Test: direct `Exec` rows: two waiting entries for one account, room, and start (second fails); the same with the first `withdrawn` (succeeds); state `pending` (fails); a missing room (fails).
   Missing: the duplicate waiting insert succeeds.
2. `JoinWaitlist` runs in one write transaction: it loads the slot view as `Book` does (a missing or deleted room returns `booking.ErrRoomNotFound` without calling `Decide`) and whether the entry's account has a `waiting` entry for that room and start; passes them as `booking.JoinView`; inserts the entry only when `Decide` returns nil, returning `Decide`'s error unchanged otherwise.
   Test: a room of capacity 1 with one confirmed booking; a `Decide` recording its view: confirmed 1, holder false, already waiting false; the entry reads back through `EntriesOf`; a second join by the same account: already waiting true; a withdrawn earlier entry does not count; a `Decide` returning an error: no row.
   Missing: the placeholder returns `ErrWaitlistNotBuilt`.
3. Two concurrent joins by one person for one slot, through `booking.Service` wired on this store: exactly one succeeds, the other returns `booking.ErrAlreadyWaiting`; a unique violation on the entries insert maps to `booking.ErrAlreadyWaiting`.
   Test: as stated, 10 rounds on fresh slots, each under a 10 s limit.
4. `WithdrawEntry` runs in one write transaction: it loads the entry by ID in any state (none returns `booking.ErrEntryNotFound` without calling `Decide`), calls `Decide`, and only on a nil error writes the returned state and ended at, returning that entry; `Decide`'s error is returned unchanged and nothing is written.
   Test: a waiting entry withdrawn through a recording `Decide`: the argument equals the stored entry, and `EntriesOf` reads it back `withdrawn` with that ended at; a refusing `Decide`: still `waiting`; an unknown ID.
5. `EntriesOf(ctx, account, from, to)` returns that account's entries in every state with start in [from, to), by start then joined at, each with its room's name, deleted rooms included.
   Test: entries in two rooms, one withdrawn, one in a room then soft deleted, one out of range, another account's; observe exactly the in range entries of that account, every field round tripped (ended at zero while waiting).
6. A busy database makes `JoinWaitlist` and `WithdrawEntry` return `booking.ErrStorageBusy`.
   Test: the busy holder, one row per method, under a 15 s limit, rolled back on every exit.
7. `ErrWaitlistNotBuilt` and its placeholder tests are gone.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/... ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist, Storage) holds the rules. This is part 1 of the task; the drops inside the book, reschedule, and delete room transactions come with the waitlist service's part 2, which changes those contracts.

Change map:
- Responsibility: `migrations/` gains the waiting entries migration. `repositories/booking/waitlist.go` replaces the placeholders with the two transactions, the read, and entry row mapping.
- Dependency: none new.
- Boundary: instants as Unix seconds, as elsewhere in this store.
- Seam: `bookingrepo.New(db)` on a temporary file; Must 3 through `booking.Service`.
- Reuse: `loadSlotView`, `countRows`, `collectRows`, `rowQuerier`, `rowScanner`, `nullableSeconds`, `cancelledInstant` (or one shared nullable instant reader if that is the clean way), `rollbackUnlessCommitted`, `storeError` (`repositories/booking`); the test helpers `openTestStore`, `seedAccounts`, `mustCreateRoom`, `mustSoftDeleteRoom`, `mustInsertBooking`, `newBookingService`, `callsWithin`, `holdWriteLock`; `booking.JoinView`, `booking.EntryJoin`, `booking.EntryWithdraw`, `booking.WaitingEntry`, `booking.EntryListing`, the entry state constants.

Function plan, in fill order:

```go
func (s *Store) JoinWaitlist(ctx context.Context, join booking.EntryJoin) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadJoinView(ctx, tx, join.Entry)
	if err != nil {
		return err
	}
	if err := join.Decide(view); err != nil {
		return err
	}
	if err := insertEntry(ctx, tx, join.Entry); err != nil {
		return err
	}
	return storeError(tx.Commit())
}
```

- `loadJoinView(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry) (booking.JoinView, error)`: the slot view through `loadSlotView` for the entry's account, room, and start, then the waiting flag.
- `insertEntry(ctx context.Context, tx *sql.Tx, entry booking.WaitingEntry) error`: a unique violation becomes `booking.ErrAlreadyWaiting`.
- `WithdrawEntry(ctx context.Context, withdraw booking.EntryWithdraw) (booking.WaitingEntry, error)`: the same shape as `CancelBooking` with `entryByID` and `updateEntryState`.
- `EntriesOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]booking.EntryListing, error)`.

Tests: positive and negative files for the waitlist store (the placeholder files become them) and the schema.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
