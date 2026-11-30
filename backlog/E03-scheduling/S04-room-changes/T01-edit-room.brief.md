# Brief: E03/S04/T01 Edit a room

## Must

1. `PUT /rooms/{id}` with the full room body of `POST /rooms` (`name`, `capacity`, `opening_hours`) by the admin answers 200 with the room as stored, in the `GET /rooms/{id}` shape. Name, capacity and hours are replaced whole; a weekday missing from `opening_hours` becomes closed.
2. Checks in the same order as create: body and field errors 400 (`invalid_request`, `invalid_field` naming the field, the same field rules as create); then a signed in non admin 403 `forbidden`; no token 401. Then, in one write transaction: an unknown or deleted room, or a non positive or non integer id, 404 `room_not_found`; a name equal ignoring case to another room not deleted 409 `room_name_taken` (the room's own name, in any case, is allowed).
3. A future slot is one whose start is after now. If any future slot of the room holds more confirmed bookings than the new capacity, or holds a confirmed booking and is outside the new opening hours, the edit is refused 409 `room_edit_strands_bookings`, and the detail names the earliest such slot start in RFC 3339 in the system zone. Shown for a capacity cut and for an hours change.
4. A refused edit changes nothing: the room reads back as before, after each of the 409s.
5. When the new capacity is higher, each future slot of the room with waiting entries promotes waiters into the new seats in line order with the skip rule, by calling the promotion function of E03/S03/T02, in the same transaction as the edit. Shown with capacity 1 to 3 and three waiters, one of whom holds a booking at that hour elsewhere: two promoted, one skipped.
6. `/rooms/{id}` answers 405 with `Allow: GET, HEAD, PUT` for other methods.
7. The stranding rule is a compute function in `services/scheduling` over the slot counts, the new capacity and the new hours; the store returns counts and holds no rule.
8. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Rooms, Waitlist, Errors). No tests: the user asked for none. Delete is T02; do not add it here.

Quoted from the user: "Admins create and edit rooms through the API. An edit that would strand future bookings is refused with the reason." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the edit rules, the stranding rule, calling promotion. `repositories/scheduling/rooms.go`: updating a room and its hours, the future slot counts. `server/rest`: the route, one problem code.
- **Dependency.** No new edge.
- **Boundary.** As for create: JSON to `RoomInput` in rest.
- **Seam.** `PUT /rooms/{id}` on the running binary.
- **Reuse.** `parseRoom`, `roomNameKey`, `RoomInput`, `Room` (`services/scheduling/room.go`), `requireAdmin`, `CreateRoom`'s order (`service.go`), `isWithinOpeningHours`, `StoredSlotStart` (`slot.go`), `promoteWaiters` (`waitlist.go`), `InWriteTx`, `writeTx.FindRoom`, `insertOpeningHours`, `rollbackOnExit` (`repositories/scheduling`), `roomRequest`, `toRoomInput`, `toRoomResponse`, `parseRoomID`, `allowedMethods` (`server/rest`).

### Function plan

```go
// services/scheduling/room.go
type SlotCount struct{ Slot SlotStart; Confirmed int }
func firstStrandedSlot(counts []SlotCount, capacity Capacity, hours OpeningHours, location *time.Location) (SlotStart, bool)
//   counts are in slot order; the first with Confirmed > capacity, or Confirmed > 0 and not within hours

// services/scheduling/errors.go
var ErrRoomEditStrandsBookings = errors.New(...)
type StrandedBookingsError struct{ Slot SlotStart }   // errors.Is(err, ErrRoomEditStrandsBookings) is true; rest reads Slot for the detail

// services/scheduling/service.go (or a new services/scheduling/roomedit.go holding the edit)
func (s *Service) EditRoom(ctx context.Context, caller accounts.Caller, id RoomID, input RoomInput) (Room, error)
//   name, capacity, hours := parseRoom(input)          -> InvalidInputError
//   requireAdmin(caller)                               -> ErrForbidden
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { room, err = s.editInTx(ctx, tx, id, edited, s.now()); return err })
func (s *Service) editInTx(ctx context.Context, tx WriteTx, id RoomID, edit Room, now time.Time) (Room, error)
//   current := tx.FindRoom(id)                                   -> ErrRoomNotFound
//   counts := tx.FutureSlotCounts(current.ID, now)
//   slot, stranded := firstStrandedSlot(counts, edit.Capacity, edit.Hours, s.location) -> &StrandedBookingsError{slot}
//   tx.UpdateRoom(edit with current.ID and roomNameKey)          -> ErrRoomNameTaken
//   edit.Capacity > current.Capacity: for each slot in tx.FutureWaitingSlots(current.ID, now): s.promoteWaiters(ctx, tx, edit, slot, now)
//   return the edited room

// WriteTx gains:
//   FutureSlotCounts(ctx, room RoomID, startsAfter time.Time) ([]SlotCount, error)    // confirmed bookings grouped by slot_start, slot order
//   FutureWaitingSlots(ctx, room RoomID, startsAfter time.Time) ([]SlotStart, error)  // distinct slot starts with waiting entries, slot order
//   UpdateRoom(ctx, room Room) error                                                  // name, name_key, capacity, hours replaced; a name clash is ErrRoomNameTaken
```

`server/rest/rooms.go`: `handleEditRoom(service, location) callerHandler`. `problems.go`: `RoomEditStrandsBookings` 409, the detail built from `StrandedBookingsError.Slot` in the system zone. `routes.go`: the route; `Allow` for `/rooms/{id}` becomes `GET, HEAD, PUT`.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 200 body with a day dropped, each 400, the 403, 401, 404s, the name cases (another room's name, own name in other case), both 409s with their detail and the room read back after each, the promotion run with the bookings and entry statuses read back, the 405 header. The commit hash.
