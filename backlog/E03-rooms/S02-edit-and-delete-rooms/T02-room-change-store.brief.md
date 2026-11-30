# Brief: E03/S02/T02 Room change store

## Must

1. `ReplaceRoom` runs in one write transaction: it loads the live room (a missing or deleted room returns `booking.ErrRoomNotFound` without calling `Decide`) and, for that room, the confirmed booking count per slot start for starts after `StartsAfter`, ordered by start, slots with no confirmed booking left out; passes them to `Decide` as a `booking.RoomEditView`; and only when `Decide` returns a nil error writes the returned room's name, name key (`booking.RoomNameKey`), capacity, and hours, returning that room. `Decide`'s error is returned unchanged and nothing is written.
   Test: a room with confirmed bookings: two at tomorrow 10:00, one at tomorrow 11:00, one cancelled at tomorrow 12:00, two at an hour ago; `StartsAfter` now; a `Decide` that records its view and returns a changed room; observe the view (10:00 with 2, 11:00 with 1, nothing else) and the room read back by `RoomByID` with the new fields and the old created at; then a `Decide` returning an error: that error, and the room read back unchanged.
   Missing: the placeholder returns `ErrRoomChangesNotBuilt`.
2. A new name whose name key another live room holds returns `booking.ErrRoomNameTaken` and writes nothing; the room's own name in another case is accepted; a name freed by a deleted room is accepted.
   Test: rows on the real store.
3. `DeleteRoom` runs the same load in one write transaction, calls `Decide`, and only on nil sets `deleted_at` to `DeletedAt`; the room then is absent from `Rooms` and `RoomByID` returns `ErrRoomNotFound`, its bookings stay readable through `BookingsOf` with the room's name, and a new room may take its name. A missing or already deleted room returns `ErrRoomNotFound` without calling `Decide`.
   Test: delete with a `Decide` returning nil, then observe each of those; delete again: `ErrRoomNotFound`, `Decide` not called; a `Decide` returning an error: that error, and the room still live.
4. A booking and a capacity cut on the same slot, run concurrently through `booking.Service` wired on this store, end in one of two states, never a slot over capacity: the booking stored and the edit refused with `*booking.EditStrandsBookingsError`, or the edit stored and the booking refused with `booking.ErrSlotFull`.
   Test: a room with capacity 2 and one confirmed booking at tomorrow 10:00; concurrently, a second person books 10:00 and the admin replaces the room with capacity 1; repeat 20 times on fresh rooms, under a 30 s limit; after each, the confirmed count at 10:00 is at most the stored capacity, and exactly one of the two calls failed with one of those errors.
   Missing: a load outside the transaction lets both succeed, leaving 2 bookings at capacity 1.
5. A busy database makes `ReplaceRoom` and `DeleteRoom` return `booking.ErrStorageBusy`.
   Test: a second pool holding a write transaction past the busy timeout, under a 15 s limit, rolled back on every exit; one row per method.
6. `ErrRoomChangesNotBuilt` and its placeholder tests are gone.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/... ./services/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Rooms, Storage) holds the rules.

Change map:
- Responsibility: `repositories/booking/room_changes.go` replaces the placeholders with the two transactions, the future slot count query, and the room update. No migration: the rooms and bookings tables already hold every column.
- Dependency: `booking store -> booking, sqlite`, as listed; tests drive `booking.Service` for Must 4 as the booking tests already do.
- Boundary: instants as Unix seconds, as elsewhere in this store.
- Seam: `bookingrepo.New(db)` on a temporary file from `sqlite.Open`; Must 4 through `booking.Service`.
- Reuse: `liveRoomByID`, `scanRoom` (`rooms.go`); `rollbackUnlessCommitted`, `storeError`, `collectRows`, `rowQuerier` (`store.go`); `encodeHours`; the test helpers `newBookingService`, `mustCreateRoom`, `mustSoftDeleteRoom`, `mustInsertBooking`, `newBookingFor` and the busy holder of the booking tests; `booking.RoomNameKey`, `booking.SlotCount`, `booking.RoomEditView`, `booking.RoomReplace`, `booking.RoomDelete`.

Function plan, in fill order:

```go
func (s *Store) ReplaceRoom(ctx context.Context, replace booking.RoomReplace) (room booking.Room, err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return booking.Room{}, storeError(err)
	}
	defer rollbackUnlessCommitted(tx, &err)
	view, err := loadRoomEditView(ctx, tx, replace.ID, replace.StartsAfter)
	if err != nil {
		return booking.Room{}, err
	}
	replaced, err := replace.Decide(view)
	if err != nil {
		return booking.Room{}, err
	}
	if err := updateRoom(ctx, tx, replaced); err != nil {
		return booking.Room{}, err
	}
	return replaced, storeError(tx.Commit())
}
```

- `DeleteRoom(ctx context.Context, del booking.RoomDelete) (err error)`: the same shape with `markRoomDeleted(ctx, tx, del.ID, del.DeletedAt)`.
- `loadRoomEditView(ctx context.Context, tx *sql.Tx, id booking.RoomID, startsAfter time.Time) (booking.RoomEditView, error)`: `liveRoomByID` in the transaction, then the counts.
- `updateRoom(ctx context.Context, tx *sql.Tx, room booking.Room) error`: errors through `storeError`, which maps the unique violation to `ErrRoomNameTaken`.
- `markRoomDeleted(ctx context.Context, tx *sql.Tx, id booking.RoomID, at time.Time) error`.

Tests: positive and negative files for room changes in this package (the placeholder negative file becomes the negative file).

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
