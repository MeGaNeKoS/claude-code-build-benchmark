# Brief: E04/S01/T02 Booking store

## Must

1. A goose migration creates `bookings`: ID primary key, room ID referencing `rooms`, account ID referencing `accounts`, slot start as Unix seconds, state limited to `confirmed` and `cancelled` by a check, created at and cancelled at as Unix seconds (cancelled at nullable); a partial unique index on account ID and slot start over confirmed rows; an index on room ID and slot start.
   Test: after `sqlite.Open`, insert directly with `Exec` two confirmed rows for one account and start in different rooms (second fails), the same with the first cancelled (succeeds), a row with state `pending` (fails), a row for a missing room (fails).
   Missing: the duplicate confirmed insert succeeds.
2. `Book` runs in one write transaction: it loads the room (a missing or deleted room returns `booking.ErrRoomNotFound` without calling `Decide`), the count of confirmed bookings of that room and start, and whether the booking's account holds a confirmed booking at that start in any room; it passes them to `Decide` as a `booking.SlotView`, and inserts the booking only when `Decide` returns nil, returning `Decide`'s error unchanged otherwise.
   Test: a room with capacity 2 and one confirmed booking at 10:00 by account A; `Book` for account B at 10:00 with a `Decide` that records its view and returns nil; observe the view (room, confirmed 1, holder false) and the stored row; then a `Decide` returning an error; observe that error and no new row; then account A at 10:00 in a second room; observe holder true; then a deleted room; observe `ErrRoomNotFound` and `Decide` not called.
   Missing: `Decide` sees counts that include cancelled bookings.
3. When the last seats are contested, exactly capacity bookings are stored: 10 concurrent `Book` calls by 10 accounts into one slot of capacity 3, each with the real `booking` rule as `Decide` (through `booking.Service.Book` wired on this store), leave exactly 3 confirmed rows, and 7 calls return `booking.ErrSlotFull`.
   Test: as stated, under a 20 s limit, with a fixed clock before the slot.
   Missing: a check outside the transaction stores more than 3.
4. One person booking the same start in two rooms at once: exactly one succeeds and the other returns `booking.ErrAlreadyBookedThisHour`. A unique violation on the bookings insert maps to that error; a unique violation on a room insert still maps to `booking.ErrRoomNameTaken`.
   Test: two concurrent `booking.Service.Book` calls by one account into two rooms at one start, under a 10 s limit.
5. `ConfirmedBookingsInRoom(ctx, roomID, from, to)` returns the confirmed bookings of that room with start at or after `from` and before `to`, ordered by start then created at; cancelled bookings and other rooms are left out.
   Test: bookings at 09:00, 10:00 (two), 11:00 (cancelled), and in another room at 10:00; ask for 09:00 to 11:00; observe the 09:00 and both 10:00 bookings in order.
6. `BookingsOf(ctx, accountID, from, to)` returns that account's bookings, confirmed and cancelled, with start at or after `from` and before `to`, ordered by start, each with its room's name, deleted rooms included.
   Test: an account's bookings in two rooms, one cancelled, one in a room then marked deleted with `Exec`, one outside the range, and another account's booking; observe exactly the in range bookings of that account with room names.
7. Every field round trips: ID, room ID, account ID, start, state, created at to the second, cancelled at absent for a confirmed booking.
   Test: book, then read back through `BookingsOf`; compare.
8. A busy database makes `Book` return `booking.ErrStorageBusy`.
   Test: a second pool holding a write transaction past the busy timeout, under a 15 s limit, rolled back on every exit.
9. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/... ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Storage, Bookings) holds the rules.

Change map:
- Responsibility: `repositories/booking/` gains bookings: `bookings.go`, which today holds the placeholders `Book`, `ConfirmedBookingsInRoom`, `BookingsOf` and `ErrBookingsNotBuilt`; all of them and the placeholder test are replaced (the `Book` transaction, the two reads, row mapping); `store.go` keeps `storeError` and gains whatever per call mapping of a unique violation Must 4 needs. `migrations/` gains the bookings migration.
- Dependency: `booking store -> booking, sqlite`, as listed. Tests also import `repositories/accounts` and `services/accounts` only to create the accounts that bookings reference, and `services/booking` to drive `Book` with the real rule.
- Boundary: instants are stored as Unix seconds in UTC and read back as `time.Time`; rows become `booking.Booking` and `booking.BookingListing`.
- Seam: `bookingrepo.New(db)` on a temporary file from `sqlite.Open`; Musts 3 and 4 through `booking.Service.Book` wired on the real store.
- Reuse: `booking.Store`, `booking.BookingWrite`, `booking.SlotView`, `booking.Booking`, `booking.BookingListing`, `booking.BookingID`, `booking.State` constants, `booking.ErrRoomNotFound`, `booking.ErrSlotFull`, `booking.ErrAlreadyBookedThisHour`, `booking.ErrStorageBusy` (`services/booking`); `storeError`, `scanRoom` and the room query in `rooms.go` (`repositories/booking`); `sqlite.IsUniqueViolation`, `sqlite.IsBusy`, `sqlite.Open`.

Function plan, in fill order:

```go
func (s *Store) Book(ctx context.Context, write booking.BookingWrite) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadSlotView(ctx, tx, write.Booking)
	if err != nil {
		return err
	}
	if err := write.Decide(view); err != nil {
		return err
	}
	if err := insertBooking(ctx, tx, write.Booking); err != nil {
		return err
	}
	return storeError(tx.Commit())
}

func (s *Store) ConfirmedBookingsInRoom(ctx context.Context, roomID booking.RoomID, from, to time.Time) ([]booking.Booking, error)
func (s *Store) BookingsOf(ctx context.Context, accountID accounts.AccountID, from, to time.Time) ([]booking.BookingListing, error)
```

- `rollbackUnlessCommitted(tx *sql.Tx, err *error)` arrives in `store.go` with this task, its first caller: when `*err` is non nil it rolls back, and a rollback failure other than `sql.ErrTxDone` is joined onto `*err` with `errors.Join`.
- `loadSlotView(ctx context.Context, tx *sql.Tx, b booking.Booking) (booking.SlotView, error)`: the room by ID within the transaction (`ErrRoomNotFound` when missing or deleted), the confirmed count, and the holder flag.
- `insertBooking(ctx context.Context, tx *sql.Tx, b booking.Booking) error`: a unique violation becomes `booking.ErrAlreadyBookedThisHour`; other errors through `storeError`.

If a name in this plan differs from what `services/booking` already declares for the same thing, use the declared one and say so in the report. Tests: positive and negative files for booking writes and for booking reads.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
