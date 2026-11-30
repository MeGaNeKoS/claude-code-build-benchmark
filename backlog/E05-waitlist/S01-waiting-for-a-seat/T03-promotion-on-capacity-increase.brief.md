# Brief: E05/S01/T03 Promotion on capacity increase

Read `ARCHITECTURE.md` first (its Rooms and Waitlist defaults). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. A room edit that raises capacity by n promotes up to n waiters per slot not yet started, in line order with the skip rule, in the same transaction as the edit: they appear in their bookings and leave their waitlists.
   Test: `tests/waitlist/capacity_promotion_positive_test.go`: capacity 1, two slots tomorrow each full with three waiters, capacity raised to 3, observing two promoted per slot and one waiting per slot. A row where the first waiter holds a booking that hour elsewhere, observing them skipped and dropped. Missing: nobody promoted.
2. Slots already started get no promotion: an entry for a slot that started (test clock moved into it) stays as it was.
   Test: positive file, reading the entry from the database file. Missing: a booking created in a started slot.
3. An edit that keeps capacity promotes nobody.
   Test: positive file: capacity 2, a slot with two bookings and one waiter, an edit changing only the name, observing the waiter still waiting and two bookings. (A lowering edit cannot leave a free seat in a slot with waiters: it is refused when below the bookings, and a full slot stays full.) Missing: n/a; this guards against promoting on every edit, and fails if the capacity check is removed and the count is computed wrongly.
4. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/edit_room.go`: after `UpdateRoom`, when capacity rose, promote. `repositories/booking/waitlist.go`: the future slots of a room that have waiters.

Dependency, Boundary: none new.

Seam: `PUT /v1/rooms/{roomID}` through `testapp.New`.

Reuse: `EditRoom`, `promoteWaiters`, `Atomically`, `SlotAt`, the harness.

### Function plan

- In `EditRoom`'s transaction, after `UpdateRoom` returns the new room: when `updated.Capacity > previous.Capacity`, for each `slot := range tx.SlotsWithWaiters(id, now)` call `promoteWaiters(ctx, tx, updated, slot, now)`.
- `Tx` gains `SlotsWithWaiters(ctx, RoomID, after time.Time) ([]Slot, error)`, slots starting after `after`, in time order.

Quoted from the user: "Automatic promotion: when a seat frees, the first in line gets the booking."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 4.
