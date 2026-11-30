# Brief: E03/S03/T02 Reschedule

## Must

1. `POST /bookings/{booking_id}/reschedule` by the owner with JSON `{"room_id": <int>, "slot_start": "<RFC 3339>"}` answers 200 with the booking at its new room and slot, the same `id` and `created_at`, status `confirmed`.
2. Body errors answer as on `POST /bookings` (400 `request_invalid`, 400 `invalid_slot_start`), through the same functions.
3. Checks, in this order, inside one transaction with the move:
   1. the new `slot_start` is not a whole hour with the system zone's offset: 422 `slot_not_on_hour`;
   2. the booking does not exist, its id is not a positive integer, or it is someone else's: 404 `booking_not_found`;
   3. the booking is cancelled: 409 `booking_cancelled`; its current slot has started: 422 `slot_started`;
   4. the new room and slot equal the current ones: 422 `reschedule_same_slot`;
   5. then every check of booking a seat on the target, with the same codes (`room_not_found`, `slot_started`, `slot_too_far_ahead`, `outside_opening_hours`, `already_booked_this_hour`, `slot_full`), except that the booking being moved does not count as the owner's booking for its own hour, so moving to another room at the same hour works.
4. After any refusal the stored booking is exactly as before. After success the old seat is free (the old slot's day view counts one fewer) and the new one is taken.
5. A move is not a status change; it goes through no transition but the room and slot update.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Bookings" decisions bind this task. A later task (E03/S04/T02) adds waitlist promotion for the freed seat inside this same transaction, after the move is written.

### Change map

- **Responsibility.** `services/scheduling/reschedule.go` (new): `Service.Reschedule` and the rule that ignores the moved booking in the target's occupancy. `services/scheduling/booking.go`: `checkChangeable` (from the cancel task), the same slot rule. `services/scheduling/errors.go`: `ErrRescheduleSameSlot`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/bookings.go`: the move query. `server/rest/bookings.go`: the route. `server/rest/problem.go`, `server/rest/router.go`.
- **Dependency.** No new edge.
- **Boundary.** As for booking a seat.
- **Seam.** `POST /bookings/{booking_id}/reschedule`.
- **Reuse.** `Grid.ParseSlotStart`, `Grid.CheckBookableSlot`, `checkSeatForCaller`, `SlotOccupancy`, `Tx.SlotOccupancy`, `Tx.FindActiveRoom`, `ownedBooking`, `checkChangeable`, `BookRequest`, `Store.InTransaction` (`services/scheduling/`); `bookRequestFrom`, `bookingIDFromPath`, `bookingResponseFrom`, `callerFrom`, `requireSignedIn`, `decodeJSONBody`, `writeJSON`, `WriteProblem` (`server/rest/`).

### Function plan

```go
// services/scheduling/reschedule.go
func (s *Service) Reschedule(ctx context.Context, caller accountsservice.AccountID, id BookingID, request BookRequest) (Booking, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart)       // ErrSlotNotOnHour
	now := s.clock.Now()
	var moved Booking
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		booking, err := s.ownedBooking(ctx, tx, caller, id)      // ErrBookingNotFound
		err = checkChangeable(booking, now)                      // ErrBookingCancelled, ErrSlotStarted
		err = checkDifferentSlot(booking, request.RoomID, slot)  // ErrRescheduleSameSlot
		room, err := tx.FindActiveRoom(ctx, request.RoomID)      // ErrRoomNotFound
		err = s.grid.CheckBookableSlot(room.Hours, slot, now)
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		err = checkSeatForCaller(withoutMovedBooking(occupancy, booking, slot), room.Capacity)
		moved, err = tx.MoveBooking(ctx, booking.ID, room.ID, slot)
		return err
	})
	return moved, err
}

// withoutMovedBooking clears CallerBookedThisHour when the moved booking itself is at that slot start.
func withoutMovedBooking(occupancy SlotOccupancy, booking Booking, slot SlotStart) SlotOccupancy
```

```go
// services/scheduling/booking.go
func checkDifferentSlot(booking Booking, room RoomID, slot SlotStart) error
// services/scheduling/service.go, Tx gains:
MoveBooking(ctx context.Context, id BookingID, room RoomID, slot SlotStart) (Booking, error) // ErrAlreadyBookedThisHour on the unique index
```

```go
// server/rest/bookings.go
func rescheduleHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
```

`toAppError` maps `ErrRescheduleSameSlot` to 422 `reschedule_same_slot`.

### Rules

From the user, this session: "Reschedule is atomic: the old booking stays if the new slot is refused. Into a full slot it's refused; they can join that waitlist themselves. It may move to another room." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply.
