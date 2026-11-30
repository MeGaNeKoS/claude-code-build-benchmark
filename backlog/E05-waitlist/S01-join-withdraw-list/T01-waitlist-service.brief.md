# Brief: E05/S01/T01 Waitlist service, part 2 of 2: drops when an hour is taken and when a room is deleted

Part 1 (entries, join, withdraw, list) is accepted as `e1dffc7`; the waitlist store's part 1 as `558ca83`. This part finishes the service task and also does the drops of the waitlist store task (E05/S01/T02 part 2): the contracts change in both packages together, so the sqlite store follows them in this one commit.

## Must

1. When a person gains a confirmed booking for an hour by booking, every `waiting` entry of that person whose start is that instant, in any room, ends `dropped` with `EndedAt` the booking's created at, in the same write transaction as the booking. A refused booking ends nothing.
   Test (service, fake store): the person waits for 10:00 in rooms B and C and for 11:00 in B, and books 10:00 in A: the two 10:00 entries are `dropped`, the 11:00 entry stays `waiting`; a refused booking (slot full) leaves all three `waiting`.
   Test (store, real SQLite through `booking.Service`): the same state; after the booking, `EntriesOf` reads the 10:00 entries `dropped` with that ended at and the 11:00 entry `waiting`.
   Missing: the 10:00 entries stay `waiting`.
2. A reschedule into an hour does the same for the new hour: the person's `waiting` entries at the target start, in any room, end `dropped` at the clock's instant, in the reschedule's transaction. A refused reschedule ends nothing. Entries for the booking's old hour are untouched.
   Test (service and store, as in Must 1): the person waits for 11:00 in room B and for 10:00 in room C, holds 10:00 in A, and moves it to 11:00 in A: the 11:00 entry is `dropped`, the 10:00 entry stays `waiting`; a refused move ends nothing.
3. Deleting a room ends every `waiting` entry of that room, whatever its start, `dropped` with `EndedAt` the delete's instant, in the delete's transaction; entries already ended keep their state. A refused delete ends nothing.
   Test (service and store): a room with no future bookings and three entries (two `waiting`, one at a started slot, one `withdrawn`); after the delete the two `waiting` ones are `dropped`, the `withdrawn` one unchanged; a delete refused for a future booking leaves them `waiting`.
4. Every drop goes through `endEntry`, so through `entryTransition`; no write sets an entry's state any other way.
5. The views carry what the rules need: `SlotView` gains `HolderWaiting []WaitingEntry` (the booking account's `waiting` entries at that start, any room); `RoomEditView` gains `Waiting []WaitingEntry` (the room's `waiting` entries). `BookingWrite.Decide` becomes `func(view SlotView) ([]WaitingEntry, error)`, returning the entries to end; `BookingMove.Decide` returns a `MoveOutcome{Booking Booking; Dropped []WaitingEntry}`; `RoomDelete.Decide` becomes `func(view RoomEditView) ([]WaitingEntry, error)`. Each store writes the returned entries' state and ended at in the same transaction before commit. The fake store follows the same contracts.
   Test: the existing store tests that hand a `Decide` to `Book`, `RescheduleBooking`, and `DeleteRoom` are updated to the new signatures and still pass; the views' new fields are observed in one store test each.
6. If writing a drop fails, the whole booking, reschedule, or delete rolls back.
   Test (store): a `Decide` returning an entry ID that does not exist makes the write fail with an error, and the booking is not stored.
   Missing: the booking is stored and the error lost.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist: "Whenever a person gains a confirmed booking for an hour (booking, rescheduling, or promotion), their other waiting entries for that hour end as `dropped`."; Rooms: "Deleting ends the room's waiting entries as `dropped`.") holds the rules. Promotion is the next story; nothing here prepares for it.

Change map:
- Responsibility: `services/booking/`: `waiting_entry.go` gains `dropEntries(entries []WaitingEntry, at time.Time) ([]WaitingEntry, error)`, the one place a batch ends `dropped`; `book.go`, `booking_change.go`, `room_change.go` return the drops from their decisions; `booking_rules.go` (`SlotView`) and `room_change.go` (`RoomEditView`) gain the fields. `repositories/booking/`: `loadSlotView` (`bookings.go`) and `loadRoomEditView` (`room_changes.go`) load the waiting entries; `waitlist.go` gains `endEntries(ctx, tx, entries)` writing each through `updateWaitingEntryState`, an entry not updated being an error; `Book`, `RescheduleBooking`, `DeleteRoom` call it before commit.
- Dependency: none new.
- Seam: `booking.Service` with the fake store; `bookingrepo.New(db)` on a temporary file, through `booking.Service` for the end to end rows.
- Reuse: `endEntry`, `entryTransition`, `checkBooking`, `movedBooking`, `moveRequest`, `checkRoomDeletable`, the fake store (`services/booking`); `loadSlotView`, `loadRoomEditView`, `updateWaitingEntryState`, `scanWaitingEntry`, `collectRows`, `rollbackUnlessCommitted` and the waitlist test helpers (`repositories/booking`).

Function plan, in fill order:

```go
func (s *Service) Book(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (Booking, error) {
	now := s.now()
	booking := s.newBooking(caller.ID, roomID, start, now)
	decide := func(view SlotView) ([]WaitingEntry, error) {
		if err := checkBooking(view, start, now, s.location); err != nil {
			return nil, err
		}
		return dropEntries(view.HolderWaiting, now)
	}
	if err := s.store.Book(ctx, BookingWrite{Booking: booking, Decide: decide}); err != nil {
		return Booking{}, err
	}
	return booking, nil
}
```

- `RescheduleBooking`'s decision: `movedBooking`, then `dropEntries(view.Target.HolderWaiting, now)`, into a `MoveOutcome`.
- `DeleteRoom`'s decision: `checkRoomDeletable`, then `dropEntries(view.Waiting, deletedAt)`.
- `endEntries(ctx context.Context, tx *sql.Tx, entries []booking.WaitingEntry) error`.

Tests: extend the positive and negative files of book, reschedule, and room delete in both packages, or new `waitlist_drops` positive and negative files where the existing ones are another area; your call by the card's rule 19.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
