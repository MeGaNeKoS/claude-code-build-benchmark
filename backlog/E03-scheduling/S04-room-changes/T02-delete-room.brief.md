# Brief: E03/S04/T02 Delete a room

## Must

1. `DELETE /rooms/{id}` by the admin, for a room with no confirmed booking whose slot start is after now, answers 204 with no body. A signed in non admin gets 403 `forbidden`; no token 401.
2. The room row stays, with `state = 'deleted'`, its hours rows and its bookings untouched. Afterwards it is absent from `GET /rooms`, and `GET /rooms/{id}`, `GET /rooms/{id}/days/{date}`, `POST /bookings`, `POST /waitlist` and `PUT /rooms/{id}` on it answer 404 `room_not_found`.
3. A room with a confirmed booking in a slot not started is refused 409 `room_has_future_bookings`, and reads back unchanged. A booking whose slot is in progress (started, not ended) does not block the delete: shown with a stand in clock in a scratch entry in the ignored `bin/scratch` folder, deleted afterwards.
4. A new room can be created with the deleted room's name, in any case, afterwards (201).
5. An already deleted room, an unknown id, or a non positive or non integer id answers 404 `room_not_found`. Order: 403 before 404.
6. The check and the state change run in one write transaction, so a booking made concurrently is either seen (409) or refused by the room lookup (404); the room is never deleted with a future confirmed booking.
7. `/rooms/{id}` answers 405 with `Allow: GET, HEAD, PUT, DELETE` for other methods.
8. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Rooms, Errors). No tests: the user asked for none.

Quoted from the user: "Deleting a room is a soft delete, refused while it has future bookings." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the delete rule. `repositories/scheduling/rooms.go`: the future booking check and the state change. `server/rest/rooms.go`: the route; one problem code.
- **Dependency.** No new edge.
- **Boundary.** Path text to `RoomID` in rest (`roomIDOf` and `parseRoomID` as edit uses them).
- **Seam.** `DELETE /rooms/{id}` on the running binary.
- **Reuse.** `requireAdmin`, `InWriteTx`, `WriteTx.FindRoom`, `FutureSlotCounts` (`services/scheduling`, `repositories/scheduling`), `roomIDOf`, `parseRoomID`, `authenticated`, `allowedMethods`, `toAppError` (`server/rest`).

### Function plan

```go
// services/scheduling
func (s *Service) DeleteRoom(ctx context.Context, caller accounts.Caller, id RoomID) error
//   requireAdmin(caller)                                         -> ErrForbidden
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { return s.deleteInTx(ctx, tx, id, s.now()) })
func (s *Service) deleteInTx(ctx context.Context, tx WriteTx, id RoomID, now time.Time) error
//   room := tx.FindRoom(id)                                      -> ErrRoomNotFound
//   counts := tx.FutureSlotCounts(room.ID, now); hasFutureBookings(counts) -> ErrRoomHasFutureBookings
//   tx.MarkRoomDeleted(room.ID)
func hasFutureBookings(counts []SlotCount) bool
// errors.go: ErrRoomHasFutureBookings
// WriteTx gains MarkRoomDeleted(ctx, room RoomID) error   // sets state deleted where state is active; no row changed is ErrRoomNotFound
```

`server/rest/rooms.go`: `handleDeleteRoom(service) callerHandler` writing 204. `problems.go`: `RoomHasFutureBookings` 409. `routes.go`: the route and the `Allow` value.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 204, the row read back, each 404 after the delete, the 409 with the room read back, the scratch clock run with an in progress booking, the name reuse, the 403, 401, 404 cases, the 405 header. The commit hash.
