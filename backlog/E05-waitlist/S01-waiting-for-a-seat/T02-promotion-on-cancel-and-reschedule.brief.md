# Brief: E05/S01/T02 Promotion on cancel and reschedule

Read `ARCHITECTURE.md` first (its Waitlist default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. Cancelling a booking in a full slot with waiters makes the earliest joined waiter's entry a confirmed booking for that room and slot, `created_at` the clock's now: it appears in their `GET /v1/me/bookings`, is gone from their `GET /v1/me/waitlist`, and the day view still shows the slot full. A second waiter keeps waiting.
   Test: `tests/waitlist/promotion_positive_test.go`, capacity 1, A booked, B joins then C joins (clock moved between), A cancels, observing B promoted and C still waiting. Missing: the seat stays free and B still waits.
2. Rescheduling a booking out of a full slot with waiters promotes into the freed slot the same way, the old room's waiters only; moving to another room in the same hour frees a seat in the old room and promotes its waiter.
   Test: positive file, two rows. Missing: no promotion.
3. A waiter who already holds a confirmed booking for that hour, in any room, is skipped and their entry deleted, and the next waiter is promoted; when every waiter is skipped the seat stays free and the slot has no entries left.
   Test: positive file: B waits in room X and books the same hour in room Y, C waits in X, the X booking is cancelled, observing C promoted, B's X entry gone, B's Y booking untouched; and a row where B is the only waiter, observing the seat free and no entry.
4. With no waiters, a cancel leaves the seat free (the E04 behavior, unchanged).
   Test: covered by `tests/bookings/cancel_positive_test.go`, which must still pass.
5. Concurrent cancels in one slot promote distinct waiters in line order and the slot never holds more confirmed bookings than its capacity.
   Test: positive file, `TestConcurrentCancelsPromoteDistinctWaitersInOrder`: capacity 3, three bookings, four waiters, the three cancels at once behind a barrier, observing the first three waiters promoted, the fourth waiting, confirmed count 3, run with `-count=20`. Missing: without the transaction, duplicates or overfill in some runs.
6. A cancel whose promotion fails part way leaves nothing changed: the booking is still confirmed and the entry still waits.
   Test: `repositories/booking/tx_test.go` beside the code, since no route can make the promotion fail: `Atomically` with work that writes the cancellation and inserts a booking and then returns an error, observing both writes absent afterwards; and work that panics, observing the same and the panic propagating. Missing: with writes outside one transaction, the cancellation remains.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/promotion.go`: `promoteWaiters`, the one function that fills freed seats from a waitlist. `services/booking/cancel.go` and `services/booking/reschedule.go`: call it inside their transaction. `repositories/booking/waitlist.go`: listing a slot's entries in order, deleting an entry.

Dependency, Boundary: none new.

Seam: the cancel and reschedule routes through `testapp.New`; `Atomically` beside its code for Must 6.

Reuse: `Cancel`, `Reschedule`, `Atomically`, `Tx`, `HoldsConfirmedAtExcept`, `noBooking`, `InsertBooking`, `CountConfirmed`, `WaitlistEntry`, the harness.

### Function plan

- `func promoteWaiters(ctx context.Context, tx Tx, room Room, slot Slot, now time.Time) error`: `free := room.Capacity - tx.CountConfirmed(room.ID, slot)`; while `free > 0`: `next := tx.FirstWaiter(room.ID, slot)` (none: return); `tx.DeleteWaitlistEntry(next)`; `tx.HoldsConfirmedAtExcept(next.UserID, slot, noBooking)` true: continue; `tx.InsertBooking(NewBooking{room, next.UserID, slot, now})`; `free--`.
- `Cancel`: after `WriteStatus`, `room := tx.FindRoom(b.RoomID)` (live or deleted; a deleted room has no future bookings, so this only matters for consistency) and `promoteWaiters(ctx, tx, room, b.Slot, now)`.
- `Reschedule`: after `MoveBooking`, the same for the old room and old slot.
- `Tx` gains `FirstWaiter(ctx, RoomID, Slot) (WaitlistEntry, bool, error)` (earliest `joined_at`, then lowest id), `DeleteWaitlistEntry(ctx, WaitlistEntry) error`, and `FindRoom(ctx, RoomID) (Room, error)` if `FindLiveRoom` cannot serve.

Quoted from the user: "Automatic promotion: when a seat frees, the first in line gets the booking. A waiter who already holds a booking for that hour is skipped, their entry dropped, and the next in line promoted." and "The seat it frees promotes the waitlist, the same as a cancel."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code; the `-count=20` result for Must 5. List the files created or changed. Give the final output of the commands in Must 7.
