# Brief: E04/S01/T02 Own bookings

Read `ARCHITECTURE.md` first. Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `GET /v1/me/bookings` answers 200 `{"bookings": [...]}` with the caller's confirmed bookings whose slot has not ended (end after now), ordered by start then id, each with `id`, `room_id`, `room_name`, `start`, `end`, `status`, `created_at`, instants through `formatInstant`.
   Test: `tests/bookings/own_bookings_positive_test.go`, a member books three slots across two rooms in an order different from their starts, observing the order and every field. Missing: 404.
2. Another person's bookings never appear; a booking whose slot ended on the test clock does not appear, and one whose slot has started but not ended does; a cancelled booking does not appear. (Cancel does not exist yet: set one row's status to `cancelled` in the database file for this case and say so in the test name.)
   Test: `tests/bookings/own_bookings_negative_test.go`, one table over the four cases (the "started, not ended" case asserts presence). Missing: all appear.
3. A booking in a room deleted after it was made still appears with that room's name. (Delete does not exist yet: set the room's `deleted_at` in the database file.)
   Test: positive file. Missing: the booking disappears or the request fails.
4. With no bookings, 200 and an empty array (`[]`, never `null`). Without a token, 401.
   Test: positive file for the empty list; negative file for 401.
5. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/own_bookings.go`: `OwnUpcomingBookings`. `repositories/booking/bookings.go`: the query. `server/rest/bookings.go`: the route and its response shape.

Dependency, Boundary: none new. A row joined with its room's name -> `booking.OwnBooking` (store).

Seam: `GET /v1/me/bookings` through `testapp.New`.

Reuse: `Booking`, `Slot`, `SlotAt`, `StatusConfirmed`, `toBookingResponse` (extend it, or a sibling that adds `room_name`), `formatInstant`, `signedIn`, `writeJSON`, the harness clients and clock and database path.

### Function plan

- `type OwnBooking struct { Booking Booking; RoomName string }`.
- `Store` gains `ListOwnConfirmedEndingAfter(ctx, accounts.UserID, endsAfter time.Time) ([]OwnBooking, error)`: confirmed bookings of the user with `slot_start + 3600 > endsAfter` in Unix seconds, joined to `rooms` whether or not deleted, ordered by `slot_start, id`.
- `func (s *Service) OwnUpcomingBookings(ctx context.Context, caller accounts.Caller) ([]OwnBooking, error)`: the store call with `s.clock()`.
- rest: `GET /v1/me/bookings` under `signedIn`, writing `{"bookings": [...]}` with a non nil slice.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 5.
