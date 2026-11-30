# Brief: E05/S02/T01 Promotion service, with the store writes of E05/S02/T02

The promotion changes the cancel, reschedule, and replace room contracts in `services/booking` and `repositories/booking` together, so this one commit also does the first criterion of the promotion store task: the store loads what the rule needs and writes its outcome inside those transactions. The store task's other tests (concurrency, the HTTP check) follow in a second brief.

## Must

1. `promote(request promotionRequest) (Promotion, error)` takes a slot's queue, the capacity to fill against, the instant, and the ID source, and returns the bookings created and the entries ended. Free seats are capacity minus the queue's confirmed count. Entries are taken oldest join first while a seat is free: an entry whose person holds a confirmed booking at that start in any room ends `dropped` and the next is taken; otherwise it ends `promoted`, a `confirmed` booking for its person in that room and start is created (ID from the source, created at the instant), the person's other `waiting` entries at that start end `dropped`, and the seat count drops by one. Entries not reached stay `waiting`. Every end goes through `endEntry`; every booking through the same constructor `Book` uses.
   Test: table rows: one seat, one eligible waiter (promoted, one booking); one seat, first waiter holds the hour (dropped, second promoted); a capacity raise of 3 with 4 eligible waiters (three promoted in join order, fourth waiting); every waiter holds the hour (all dropped, no booking); nobody waiting (empty outcome); the promoted person waits in another room at that hour (that entry dropped); no free seat (empty outcome).
   Missing: the placeholder returns an empty outcome, failing each promoting row.
2. Cancel promotes into the seat it frees, in its write transaction: the cancel's decision gets the cancelled booking's slot queue (confirmed count without the cancelled booking) and returns the cancelled booking with the promotion; the store writes both before commit.
   Test (service, fake store): a full slot with two waiters, the first holding the hour elsewhere: after the cancel, the first is `dropped`, the second `promoted` with a confirmed booking in that slot. A refused cancel promotes nobody.
   Test (store, real SQLite through `booking.Service`): the same state; `BookingsOf` shows the promoted person's booking and `EntriesOf` both ends.
3. Reschedule promotes into the slot it leaves, in its write transaction, the same way, after the move's own drops; a refused reschedule promotes nobody.
   Test (service and store, as in Must 2): a full slot with one waiter; the holder moves to another hour: the waiter is promoted into the old slot.
4. Replace room promotes in every future slot it raises above its confirmed count, against the new capacity, oldest join first per slot; a refused replace promotes nobody; a replace that lowers or keeps capacity promotes nobody.
   Test (service and store): capacity 1 raised to 3, slot 10:00 with 3 waiters and slot 11:00 with 1 waiter: two promoted at 10:00 in join order, the third waiting, one at 11:00.
5. The views and outcomes carry this: a `SlotQueue{Room, Start, Confirmed, Waiting []QueuedEntry}` with `QueuedEntry{Entry, HoldsHour, OtherWaiting}`, oldest join first; `BookingCancel.Decide` becomes `func(view CancelView) (CancelOutcome, error)` with `CancelView{Current Booking; Vacated SlotQueue}` and `CancelOutcome{Booking Booking; Promotion Promotion}`; `MoveView` gains `Vacated SlotQueue` and `MoveOutcome` gains `Promotion`; `RoomEditView` gains `Queues []SlotQueue` (future slots after `StartsAfter` with at least one waiting entry) and `RoomReplace.Decide` returns `RoomReplaceOutcome{Room Room; Promotion Promotion}`. The store inserts each promoted booking and writes each ended entry in the same transaction; the fake store follows the same contracts.
   Test: one store test per view observing the loaded queue (holder flag and other waiting entries included); the existing store tests handing a `Decide` to these three writes are updated to the new signatures and still pass.
6. If any write of the promotion fails, the whole request rolls back: the cancel, move, or replace, the promoted bookings, and every end.
   Test (store): a `Decide` returning a promotion whose ended entry ID does not exist: the write fails, the booking reads back unchanged (still confirmed, or in its old slot, or the room unchanged), and no promoted booking is stored.
7. The service tests of cancel, reschedule, and replace room that held the freed seat staying free are updated where people wait, and named in the report; with nobody waiting the seat stays free, shown by one row per write.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist: Promotion, and "Whenever a person gains a confirmed booking for an hour") holds the rules.

Change map:
- Responsibility: `services/booking/` gains a new `promotion.go` (`SlotQueue`, `QueuedEntry`, `Promotion`, `promotionRequest`, `promote`); `booking_change.go` and `room_change.go` gain the views, outcomes, and the calls to `promote`. `repositories/booking/` gains a new `promotion.go` loading a slot's queue in a transaction (`loadSlotQueue`) and writing a `Promotion` (`writePromotion`), called from `CancelBooking`, `RescheduleBooking`, `ReplaceRoom`.
- Dependency: none new.
- Seam: `promote` by table test; `booking.Service` with the fake store; `bookingrepo.New(db)` through `booking.Service` for the end to end rows.
- Reuse: `endEntry`, `dropEntries`, `newBooking`, `cancelledBooking`, `movedBooking`, `replacedRoom`, the fake store (`services/booking`); `insertBooking`, `endEntries`, `countRows`, `liveRoomByID`, `scanWaitingEntry`, `collectRows` and the waitlist test helpers (`repositories/booking`).

Function plan, in fill order:

```go
type promotionRequest struct {
	queue    SlotQueue
	capacity int
	at       time.Time
	newID    func() string
}

func (s *Service) CancelBooking(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error) {
	now := s.now()
	decide := func(view CancelView) (CancelOutcome, error) {
		cancelled, err := cancelledBooking(view.Current, caller.ID, now)
		if err != nil {
			return CancelOutcome{}, err
		}
		promotion, err := promote(promotionRequest{queue: view.Vacated, capacity: view.Vacated.Room.Capacity, at: now, newID: s.newID})
		if err != nil {
			return CancelOutcome{}, err
		}
		return CancelOutcome{Booking: cancelled, Promotion: promotion}, nil
	}
	return s.store.CancelBooking(ctx, BookingCancel{ID: id, Decide: decide})
}
```

- Reschedule: after `movedBooking`'s own drops, `promote` over `view.Vacated` with its room's capacity.
- Replace room: after `replacedRoom`, `promote` over each of `view.Queues` with the replaced room's capacity, joined into one `Promotion`.
- `loadSlotQueue(ctx context.Context, tx *sql.Tx, roomID booking.RoomID, start time.Time, without booking.BookingID) (booking.SlotQueue, error)`: the room (a deleted room gives an empty queue), the confirmed count without `without`, the waiting entries oldest first, and per entry its person's holder flag and other waiting entries at that start.
- `writePromotion(ctx context.Context, tx *sql.Tx, promotion booking.Promotion) error`: `insertBooking` each booking, then `endEntries`.

Tests: positive and negative files for promotion in each package; update the files of the three writes.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
