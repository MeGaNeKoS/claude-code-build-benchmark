# Brief: E03/S02/T02 Delete room

Read `ARCHITECTURE.md` first (its Rooms default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `DELETE /v1/rooms/{roomID}` by the admin answers 204. Afterwards: the room is absent from `GET /v1/rooms`; `GET /v1/rooms/{roomID}`, its day view, booking it, and editing it answer 404 `room_not_found`; a new room can take its name.
   Test: `tests/rooms/delete_room_positive_test.go`. Missing: 405.
2. Refused with 409 `room_has_future_bookings`, and the room still live afterwards, while it has a confirmed booking for a slot not yet started. A cancelled booking, and a booking whose slot has started (test clock moved past it), do not block.
   Test: `tests/rooms/delete_room_negative_test.go` for the refusal; positive file for the two non blocking cases. Missing: 204 for the refusal.
3. A member gets 403 `admin_only`; a missing, already deleted, or non numeric room gets 404 `room_not_found`; no token gets 401.
   Test: negative file, one table.
4. The deleted room's existing bookings are kept: a past booking in it still appears in its owner's `GET /v1/me/bookings` while its slot has not ended, with the room's name.
   Test: positive file: a booking whose slot has started but not ended, delete the room, read the owner's bookings. Missing: the booking disappears.
5. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/delete_room.go`: `DeleteRoom`. `repositories/booking/rooms.go`: marking a room deleted. `repositories/booking/bookings.go`: whether a room has a future confirmed booking. `server/rest/rooms.go`: the route. `server/rest/problems.go`: `roomHasFutureBookings` 409.

Dependency, Boundary: none new.

Seam: the route through `testapp.New`.

Reuse: `requireAdmin`, `Atomically`, `FindLiveRoom`, `FutureConfirmedCounts` (or a narrower existence query), `parseRoomID`, the cancel and own bookings routes, the harness clock.

### Function plan

Top, `Service.DeleteRoom(ctx, caller, id)`: `requireAdmin`; `Atomically(func(tx) { tx.FindLiveRoom(id); tx.HasFutureConfirmed(id, now)` true: `ErrRoomHasFutureBookings`; `tx.MarkRoomDeleted(id, now)` `})`.

- `var ErrRoomHasFutureBookings`.
- `Tx` gains `HasFutureConfirmed(ctx, RoomID, after time.Time) (bool, error)` and `MarkRoomDeleted(ctx, RoomID, at time.Time) error`.

Quoted from the user: "Deleting a room is a soft delete, refused while it has future bookings."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 5.
