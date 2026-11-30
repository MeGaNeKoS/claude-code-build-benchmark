# Brief: E04/S02/T02 Change booking store

## Must

1. `CancelBooking` runs in one write transaction: it loads the booking by ID in any state (none returns `booking.ErrBookingNotFound` without calling `Decide`), calls `Decide` with it, and only when `Decide` returns a nil error writes the returned booking's state and cancelled at, returning that booking. `Decide`'s error is returned unchanged and nothing is written.
   Test: a confirmed booking; a `Decide` that records its argument and returns it cancelled at a fixed instant; observe the argument equals the stored booking and `BookingsOf` reads it back `cancelled` with that cancelled at; then a `Decide` returning an error on another booking: that error, and the booking reads back confirmed; an unknown ID: `ErrBookingNotFound`, `Decide` not called.
   Missing: the placeholder returns `ErrBookingChangesNotBuilt`.
2. A cancelled booking frees its seat and its hour at once: after cancelling the only booking of a capacity 1 slot, another person books that slot, and the same person books the same start in another room, both through `booking.Service` wired on this store.
   Test: in the cancel positive file.
3. `RescheduleBooking` runs in one write transaction: it loads the booking by ID (none is `ErrBookingNotFound`, `Decide` not called); loads the target slot view for `RoomID` and `Start` with the room, the confirmed count at that start, and the holder flag counting the account's confirmed bookings at that start other than this booking, or `Target` nil when the target room is missing or deleted; calls `Decide` with `booking.MoveView`; and only on a nil error writes the returned booking's room and start, returning it. On an error nothing is written: the booking reads back with its old room and start.
   Test: a booking at 10:00 in room A; a `Decide` recording its view: target room B at 10:00 shows holder false (this booking ignored) and B's confirmed count; target a deleted room shows `Target` nil; a `Decide` returning the moved booking: `BookingsOf` reads it in room B at 10:00 with its ID and created at; a `Decide` returning an error: read back unchanged.
4. Concurrent reschedules of two people's bookings into the last seat of a slot, through `booking.Service`: exactly one succeeds, the other returns `booking.ErrSlotFull` and its booking reads back unchanged.
   Test: target slot capacity 2 with one booking; two people with bookings elsewhere reschedule into it at once; repeat 10 times on fresh rooms, each round under a 10 s limit; observe the confirmed count at the target never above 2.
   Missing: a view read outside the transaction lets both move in.
5. A unique violation writing a reschedule (one person moving into an hour they hold elsewhere, raced) maps to `booking.ErrAlreadyBookedThisHour`, as the insert does.
   Test: one person with bookings at 09:00 in room A and 10:00 in room B; at once, through `booking.Service`, the 09:00 booking moves to 11:00 in room C and the 10:00 booking moves to 11:00 in room D: exactly one succeeds, the other returns `ErrAlreadyBookedThisHour` and reads back unchanged, under a 10 s limit.
6. A busy database makes both methods return `booking.ErrStorageBusy`.
   Test: the busy holder of the booking tests, one row per method, under a 15 s limit, rolled back on every exit.
7. `ErrBookingChangesNotBuilt` and its placeholder tests are gone.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/... ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Bookings, Storage) holds the rules. No migration: the bookings table already holds every column.

Change map:
- Responsibility: `repositories/booking/booking_changes.go` replaces the placeholders with the two transactions, the booking by ID read, the target view, and the two updates. `bookings.go` keeps `Book` and the reads; the slot view loading it holds is reused, not copied: give `loadSlotView` (or a function it calls) the booking ID to ignore in the holder count if that is the clean way to share it.
- Dependency: none new.
- Boundary: instants as Unix seconds, as elsewhere in this store.
- Seam: `bookingrepo.New(db)` on a temporary file; Musts 2, 4, 5 through `booking.Service` wired on this store.
- Reuse: `loadSlotView`, `countRows`, `scanBooking`, `bookingRow`, `bookingColumns`, `nullableSeconds`, `insertBooking`'s unique violation mapping (`bookings.go`); `liveRoomByID` (`rooms.go`); `rollbackUnlessCommitted`, `storeError` (`store.go`); the test helpers `newBookingService`, `mustCreateRoom`, `mustSoftDeleteRoom`, `mustInsertBooking`, `newBookingFor`, and the busy holder.

Function plan, in fill order:

```go
func (s *Store) RescheduleBooking(ctx context.Context, move booking.BookingMove) (moved booking.Booking, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Booking{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	current, err := bookingByID(ctx, tx, move.ID)
	if err != nil {
		return booking.Booking{}, err
	}
	target, err := loadMoveTarget(ctx, tx, current, move.RoomID, move.Start)
	if err != nil {
		return booking.Booking{}, err
	}
	moved, err = move.Decide(booking.MoveView{Current: current, Target: target})
	if err != nil {
		return booking.Booking{}, err
	}
	if err := updateBookingSlot(ctx, tx, moved); err != nil {
		return booking.Booking{}, err
	}
	return moved, storeError(tx.Commit())
}
```

- `CancelBooking(ctx context.Context, cancel booking.BookingCancel) (booking.Booking, error)`: the same shape with `bookingByID`, `Decide`, `updateBookingState`.
- `bookingByID(ctx context.Context, querier rowQuerier, id booking.BookingID) (booking.Booking, error)`: `sql.ErrNoRows` becomes `booking.ErrBookingNotFound`.
- `loadMoveTarget(ctx context.Context, tx *sql.Tx, current booking.Booking, roomID booking.RoomID, start time.Time) (*booking.SlotView, error)`: nil with no error when the room is missing or deleted.
- `updateBookingSlot`, `updateBookingState`: a unique violation becomes `booking.ErrAlreadyBookedThisHour`; other errors through `storeError`.

Tests: positive and negative files for booking changes in this package (the placeholder negative file becomes the negative file).

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
