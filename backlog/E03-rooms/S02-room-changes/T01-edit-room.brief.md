# Brief: E03/S02/T01 Edit room

Read `ARCHITECTURE.md` first (its Rooms default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `PUT /v1/rooms/{roomID}` by the admin with the same body as create replaces the room's name, capacity, and hours and answers 200 with the new room; `GET /v1/rooms/{roomID}` then answers the new values.
   Test: `tests/rooms/edit_room_positive_test.go`. Missing: 405.
2. A member gets 403 `admin_only`; a missing, deleted (set `deleted_at` in the database file), or non numeric room gets 404 `room_not_found`; no token gets 401.
   Test: `tests/rooms/edit_room_negative_test.go`, one table.
3. The create rules apply with the same codes: every 422 and 400 case of E03/S01/T01 (one row each for a bad name, a bad capacity, a bad day, and an unknown field is enough here, since the rule functions are shared and table tested); `room_name_taken` for another live room's name; the room's own current name, in another case, is accepted.
   Test: negative file for the refusals; positive file for the own name.
4. Refused with 409 `room_edit_strands_bookings`, the problem body carrying `"affected_bookings": <int>`, and the room unchanged afterwards: new hours that leave confirmed bookings for slots not yet started outside them (affected: each such booking); a new capacity below the confirmed bookings of a slot not yet started (affected: the bookings above the new capacity in each such slot). Both at once add up.
   Test: negative file, one table: hours narrowed past two bookings (2), capacity 3 to 1 under a slot with 3 bookings (2), both (4); each reading the room back. Missing: 200.
5. Bookings for slots already started, and cancelled bookings, never block an edit.
   Test: positive file: a booking whose slot has started (move the test clock past it) and a cancelled one (cancel it through the route) outside the new hours, observing 200. Missing: 409.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/edit_room.go`: `EditRoom` and the stranding rule as a pure function. `repositories/booking/rooms.go`: updating a room and its hours. `repositories/booking/bookings.go`: future confirmed counts per slot for a room. `server/rest/rooms.go`: the route. `server/rest/problems.go`: `roomEditStrandsBookings` 409 with the `affected_bookings` member.

Dependency, Boundary: none new. The problem type gains an optional extension member written only when set.

Seam: the route through `testapp.New`; the stranding rule beside its code (`services/booking/edit_room_test.go`, a table over hours and capacity changes).

Reuse: `checkRoomInput`, `roomNameKey`, `requireAdmin`, `insideOpeningHours`, `SlotAt`, `Atomically`, `FindLiveRoom`, `sqlite.IsUniqueViolation`, `parseRoomID`, `toWeeklyHours`, `toRoomResponse`, `roomRequest`, the cancel route for Must 5, the harness clock.

### Function plan

Top, `Service.EditRoom(ctx, caller, id, input)`: `requireAdmin`; `checkRoomInput`; `Atomically(func(tx) { tx.FindLiveRoom(id); uses := tx.FutureConfirmedCounts(id, now)` (slot start Unix seconds to count, slots starting after now); `affected := strandedBookings(uses, input.Hours, input.Capacity, s.location)`; `affected > 0`: `&RoomEditStrandsBookingsError{Affected: affected}`; `tx.UpdateRoom(id, input, roomNameKey(input.Name))` `})`.

- `func strandedBookings(counts map[int64]int, hours WeeklyHours, capacity int, location *time.Location) int`: for each slot, all its bookings when outside `hours`, else the count above `capacity`.
- `type RoomEditStrandsBookingsError struct { Affected int }`.
- `Tx` gains `FutureConfirmedCounts(ctx, RoomID, after time.Time) (map[int64]int, error)` and `UpdateRoom(ctx, RoomID, RoomInput, nameKey string) (Room, error)` (replaces the hours rows in the same transaction; maps the name index to `ErrRoomNameTaken`).

Quoted from the user: "An edit that would strand future bookings is refused with the reason."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 6.
