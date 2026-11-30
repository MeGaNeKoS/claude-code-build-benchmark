# Brief: E03/S05/T01 Edit a room

## Must

1. `PUT /rooms/{room_id}` by the admin with the body of `POST /rooms` (name, capacity, hours) answers 200 with the room as replaced, in the shape of `GET /rooms/{room_id}`. Name, capacity, and every weekday's hours are replaced together; a weekday absent from the body is closed afterwards.
2. Body and validation errors answer exactly as on `POST /rooms` (400 `request_invalid` with field errors, 422 `invalid_room_name`, `invalid_capacity`, `invalid_opening_hours`), through the same functions. A name another room not deleted holds answers 409 `room_name_taken`; keeping the room's own name, in any letter case, is allowed.
3. Checks, in this order: the admin check (401 without a token, 403 `admin_only` for a person); a path id that is not a positive integer: 404 `room_not_found`, through `roomIDFromPath`; the body and validation of Must 2; the room is unknown or deleted: 404 `room_not_found`; then the strand check of Must 4; then the name check.
4. The edit is refused 409 `room_change_strands_bookings` when a confirmed booking in a slot whose start is after the clock's time would fall outside the new hours, or such a slot would hold more confirmed bookings than the new capacity. The problem body carries an extension member `affected_slot_starts`: each such slot start once, ascending, RFC 3339 in the system zone. The `detail` sentence says the change would strand bookings in the listed slots. Bookings in slots already started never count.
5. After any refusal the room, its hours, its bookings, and its waitlist entries are exactly as before.
6. When the new capacity is above the old one, every slot of the room whose start is after the clock's time and that has a `waiting` entry is filled by `fillFreedSeats`, with the room as replaced, in the same transaction as the edit. A failure there rolls back the edit and the caller gets the error.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Rooms" and "Waitlist" decisions bind this task. The next task (E03/S05/T02, delete a room) uses the unstarted bookings query added here.

### Change map

- **Responsibility.** `services/scheduling/room_changes.go` (new): `Service.UpdateRoom` and the strand rule; it also takes the delete use case in the next task. `services/scheduling/errors.go`: `RoomChangeStrandsBookingsError`. `services/scheduling/slot.go`: `Grid.LocalInstant`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/store.go`: replacing a room and its hours. `repositories/scheduling/bookings.go`: unstarted confirmed bookings of a room. `repositories/scheduling/waitlist.go`: slot starts with waiting entries. `server/rest/rooms.go`: the handler. `server/rest/problem.go`: the code, the extension member, the mapping. `server/rest/router.go`: the route.
- **Dependency.** No new edge.
- **Boundary.** The request body becomes `RoomSpecRequest` in `server/rest` and `RoomSpec` in `NewRoomSpec`, as for creating a room. Slot starts leave the service as `time.Time` in the system zone and become RFC 3339 strings in `toAppError`.
- **Seam.** `PUT /rooms/{room_id}`.
- **Reuse.** `NewRoomSpec`, `RoomSpec`, `Room`, `Tx.FindActiveRoom`, `fillFreedSeats`, `Grid.isWithinOpeningHours`, `Store.InTransaction`, `ErrRoomNotFound`, `ErrRoomNameTaken` (`services/scheduling/`); `insertRoomHoursSQL`, `isUniqueViolation`, `scanBooking` or `scanBookingRecord` (`repositories/scheduling/`); `decodeJSONBody`, `roomSpecRequestFrom`, `roomIDFromPath`, `roomResponseFrom`, `requireSignedIn`, `requireAdmin`, `writeJSON`, `WriteProblem`, `NewAppError` (`server/rest/`).

### Function plan

```go
// services/scheduling/room_changes.go
func (s *Service) UpdateRoom(ctx context.Context, id RoomID, request RoomSpecRequest) (Room, error) {
	spec, err := NewRoomSpec(request)                               // ErrInvalidRoomName, ErrInvalidCapacity, *InvalidOpeningHoursError
	now := s.clock.Now()
	var updated Room
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		current, err := tx.FindActiveRoom(ctx, id)                   // ErrRoomNotFound
		bookings, err := tx.UnstartedConfirmedBookingsOfRoom(ctx, current.ID, now)
		if stranded := s.grid.strandedSlotStarts(bookings, spec); len(stranded) > 0 {
			return &RoomChangeStrandsBookingsError{SlotStarts: s.grid.localInstants(stranded)}
		}
		updated, err = tx.ReplaceRoom(ctx, current.ID, spec)         // ErrRoomNameTaken, ErrRoomNotFound
		if !isCapacityRaise(current.Capacity, updated.Capacity) { return nil }
		return fillWaitedSlots(ctx, tx, updated, now)
	})
	return updated, err
}

// fillWaitedSlots fills each unstarted slot of the room that has a waiting entry.
func fillWaitedSlots(ctx context.Context, tx Tx, room Room, now time.Time) error // tx.WaitedSlotStartsOfRoom, then fillFreedSeats per slot
func isCapacityRaise(old, updated Capacity) bool
// strandedSlotStarts gives each slot start, once and ascending, whose bookings fall outside spec.Hours or exceed spec.Capacity.
func (g Grid) strandedSlotStarts(bookings []Booking, spec RoomSpec) []SlotStart
func (g Grid) localInstants(slots []SlotStart) []time.Time
```

```go
// services/scheduling/slot.go
// LocalInstant gives the slot start in the system zone.
func (g Grid) LocalInstant(slot SlotStart) time.Time
```

```go
// services/scheduling/errors.go
type RoomChangeStrandsBookingsError struct{ SlotStarts []time.Time } // in the system zone
func (e *RoomChangeStrandsBookingsError) Error() string
```

```go
// services/scheduling/service.go, Tx gains:
UnstartedConfirmedBookingsOfRoom(ctx context.Context, room RoomID, now time.Time) ([]Booking, error) // slot_start after now, ascending
WaitedSlotStartsOfRoom(ctx context.Context, room RoomID, now time.Time) ([]SlotStart, error)         // distinct, slot_start after now, status waiting
ReplaceRoom(ctx context.Context, id RoomID, spec RoomSpec) (Room, error)                            // name and capacity updated on the active row, hours deleted and inserted again
```

`InsertRoom` and `ReplaceRoom` share one function that writes a room's hours rows.

```go
// server/rest/rooms.go
func updateRoomHandler(service *schedulingservice.Service) http.HandlerFunc
```

`AppError` gains `AffectedSlotStarts []string`, and `problemBody` gains `AffectedSlotStarts []string \`json:"affected_slot_starts,omitempty"\``, set from it in `WriteProblem`. `toAppError` maps `*RoomChangeStrandsBookingsError` with `errors.As` to `ProblemCodeRoomChangeStrandsBookings` (409), formatting each slot start with `time.RFC3339`. The route is `PUT /rooms/{room_id}` behind `requireSignedIn` and `requireAdmin`.

### Rules

From the user, this session: "Admins create and edit rooms through the API. An edit that would strand future bookings is refused with the reason." "Automatic promotion: when a seat frees, the first in line gets the booking." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`, loaded before your first edit; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back, and for 4, 5, 6 the stored rows after. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply. Name any departure from the function plan.
