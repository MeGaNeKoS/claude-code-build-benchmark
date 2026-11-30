# Brief: E03/S05/T02 Delete a room

## Must

1. `DELETE /rooms/{room_id}` by the admin answers 204 with no body when the room holds no confirmed booking in a slot whose start is after the clock's time. The room's row gets status `deleted` and `deleted_at` set to the clock's time.
2. Afterwards the room is absent from `GET /rooms`; `GET /rooms/{room_id}`, `GET /rooms/{room_id}/slots`, `PUT /rooms/{room_id}`, `POST /bookings` and `POST /waitlist-entries` for it answer 404 `room_not_found`; and `POST /rooms` with the same name answers 201.
3. With such a booking it is refused 409 `room_has_future_bookings`, and the room is unchanged.
4. The room's past bookings and cancelled bookings stay stored unchanged.
5. Checks, in this order: the admin check (401 without a token, 403 `admin_only` for a person); a path id that is not a positive integer: 404 `room_not_found`, through `roomIDFromPath`; the room is unknown or already deleted: 404 `room_not_found`; then the check of Must 3. The read, the check, and the write run in one transaction.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Rooms" decisions bind this task.

### Change map

- **Responsibility.** `services/scheduling/room_changes.go`: `Service.DeleteRoom`. `services/scheduling/errors.go`: `ErrRoomHasFutureBookings`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/store.go`: marking a room deleted. `server/rest/rooms.go`: the handler. `server/rest/problem.go`, `server/rest/router.go`.
- **Dependency.** No new edge.
- **Boundary.** None new.
- **Seam.** `DELETE /rooms/{room_id}`.
- **Reuse.** `Tx.FindActiveRoom`, `Tx.UnstartedConfirmedBookingsOfRoom` (from E03/S05/T01), `Store.InTransaction`, `ErrRoomNotFound`, `RoomDeleted` (`services/scheduling/`); `roomIDFromPath`, `requireSignedIn`, `requireAdmin`, `WriteProblem` (`server/rest/`).

### Function plan

```go
// services/scheduling/room_changes.go
func (s *Service) DeleteRoom(ctx context.Context, id RoomID) error {
	now := s.clock.Now()
	return s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := tx.FindActiveRoom(ctx, id)                                  // ErrRoomNotFound
		bookings, err := tx.UnstartedConfirmedBookingsOfRoom(ctx, room.ID, now)
		if len(bookings) > 0 { return ErrRoomHasFutureBookings }
		return tx.MarkRoomDeleted(ctx, room.ID, now)                             // ErrRoomNotFound when no active row changed
	})
}
```

```go
// services/scheduling/service.go, Tx gains:
MarkRoomDeleted(ctx context.Context, id RoomID, deletedAt time.Time) error
```

```go
// server/rest/rooms.go
func deleteRoomHandler(service *schedulingservice.Service) http.HandlerFunc // 204 on success
```

`toAppError` maps `ErrRoomHasFutureBookings` to `ProblemCodeRoomHasFutureBookings` (409), with a detail saying the room has confirmed bookings in slots not started. The route is `DELETE /rooms/{room_id}` behind `requireSignedIn` and `requireAdmin`.

### Rules

From the user, this session: "Deleting a room is a soft delete, refused while it has future bookings." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`, loaded before your first edit; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back, and for 1, 3, 4 the stored rows after. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply. Name any departure from the function plan.
