# Brief: E03/S04/T02 Promotion on a freed seat

## Must

1. A cancel, and a reschedule out of a slot, fill the freed seat in the same transaction as the cancel or move: the earliest `waiting` entry for that room and slot (by `joined_at`, then id) becomes `promoted`, and its owner gets a new confirmed booking there with the promotion time as `created_at`. It shows in their `GET /me/bookings` and leaves their `GET /me/waitlist-entries`.
2. An entry whose owner already holds a confirmed booking at that slot start in any room becomes `skipped`, and the next entry is tried, until a seat is filled or no `waiting` entry is left.
3. Filling stops once the slot's confirmed bookings reach the room's capacity, so a slot never holds more than capacity.
4. Nothing is promoted for a slot whose start is at or before the clock's time.
5. If any step of filling fails, the cancel or move that triggered it is rolled back with it, and the caller gets the error.
6. Only one function moves an entry out of `waiting` (to `promoted` or `skipped`) and it refuses any entry not `waiting`; no other code sets an entry's status.
7. Simultaneous cancels in one slot promote distinct waiters, one per freed seat. Show it with concurrent requests and report the resulting rows.
8. Filling a freed seat is one function, so the capacity raise in E03/S05/T01 calls it rather than copying it.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Waitlist" decisions bind this task.

### Change map

- **Responsibility.** `services/scheduling/promotion.go` (new): `fillFreedSeats` and the step rule. `services/scheduling/waitlist.go`: `resolveWaitlistEntry`, the one transition function. `services/scheduling/cancel.go`, `services/scheduling/reschedule.go`: call `fillFreedSeats` after the write. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/waitlist.go`: earliest waiting entry, saving an entry's status. `repositories/scheduling/bookings.go`: confirmed seats in a slot, whether an account holds a booking at a slot start.
- **Dependency.** No new edge.
- **Boundary.** None new.
- **Seam.** `POST /bookings/{booking_id}/cancel`, `POST /bookings/{booking_id}/reschedule`.
- **Reuse.** `Tx.InsertBooking`, `NewBooking`, `Tx.FindActiveRoom`, `Tx.SlotOccupancy`, `hasStarted`, `WaitlistEntry`, `WaitlistStatus`, `Service.Cancel`, `Service.Reschedule` (`services/scheduling/`).

### Function plan

```go
// services/scheduling/promotion.go
// fillFreedSeats promotes waiters into the room's free seats at slot, skipping waiters who hold a booking at that hour.
func (s *Service) fillFreedSeats(ctx context.Context, tx Tx, room Room, slot SlotStart, now time.Time) error {
	if hasStarted(slot, now) { return nil }
	for {
		seats, err := tx.ConfirmedSeats(ctx, room.ID, slot)
		if !hasFreeSeat(seats, room.Capacity) { return nil }
		entry, found, err := tx.EarliestWaitingEntry(ctx, room.ID, slot)
		if !found { return nil }
		held, err := tx.HasConfirmedBookingAt(ctx, entry.AccountID, slot)
		err = s.settleWaiter(ctx, tx, entry, held, now)
	}
}

// settleWaiter skips a waiter who holds a booking at that hour, or promotes them with a new booking.
func (s *Service) settleWaiter(ctx context.Context, tx Tx, entry WaitlistEntry, holdsBookingThisHour bool, now time.Time) error
func hasFreeSeat(confirmedSeats int, capacity Capacity) bool
```

```go
// services/scheduling/waitlist.go
type WaitlistOutcome int // promoted or skipped; a switch names both and its default returns an error
// resolveWaitlistEntry is the only function that changes an entry's status: waiting becomes promoted or skipped.
func resolveWaitlistEntry(entry WaitlistEntry, outcome WaitlistOutcome) (WaitlistEntry, error)
```

```go
// services/scheduling/service.go, Tx gains:
ConfirmedSeats(ctx context.Context, room RoomID, slot SlotStart) (int, error)
EarliestWaitingEntry(ctx context.Context, room RoomID, slot SlotStart) (WaitlistEntry, bool, error)
HasConfirmedBookingAt(ctx context.Context, account accountsservice.AccountID, slot SlotStart) (bool, error)
SaveWaitlistStatus(ctx context.Context, entry WaitlistEntry) error
```

`Cancel` calls `fillFreedSeats(ctx, tx, room, booking.SlotStart, now)` after `SaveCancellation`, with the booking's room from `tx.FindActiveRoom`. `Reschedule` calls it for the old room and old slot after `MoveBooking`. Where the existing `SlotOccupancy` already answers a question here, reuse it instead of the new method and say so.

### Rules

From the user, this session: "Automatic promotion: when a seat frees, the first in line gets the booking. A waiter who already holds a booking for that hour is skipped, their entry dropped, and the next in line promoted." "The seat it frees promotes the waitlist, the same as a cancel." "No notifications." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back, and for 1, 2, 7 the stored rows after. For each What Breaks line under "A Store" and "A Duty Owed On Every Exit", name the function that handles it.
