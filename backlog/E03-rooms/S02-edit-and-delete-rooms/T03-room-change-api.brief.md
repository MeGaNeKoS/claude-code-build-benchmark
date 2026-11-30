# Brief: E03/S02/T03 Room change API

## Must

1. `PUT /v1/rooms/{id}` by the admin with the create body answers 200 with the room in the create response shape, the same ID and `created_at`, and the new name, capacity, and hours. The body is decoded, checked, and refused exactly as `POST /v1/rooms` does (same 400 and 422 cases).
   Test: `httptest` on the rooms rig; the admin creates a room, replaces it with a new name, capacity, and Tuesday hours; observe every field of the response and of `GET /v1/rooms/{id}`; a body with capacity 0 answers 422 `validation_failed` with field `capacity`.
   Missing: 405 or 404, the route does not exist.
2. `PUT` and `DELETE` on `/v1/rooms/{id}` by a member answer 403 `permission_required`, without a token 401 `authorization_required`; an unknown or deleted room answers 404 `room_not_found`; a name taken by another live room answers 409 `room_name_taken`.
   Test: rows in the room change negative file.
3. A replace that strands bookings answers 409 `edit_strands_bookings` with the problem extension members `stranded_slots`, a list of the stranded slot starts in RFC 3339 in the configured zone, at most 20, and `stranded_total`, the number of all of them. Other problems carry neither member.
   Test: a room open every day 0 to 24 with capacity 2; members booking 2 slots tomorrow; replace with Monday to Sunday closed: 409, `stranded_slots` the two starts in order, `stranded_total` 2; the room unchanged on `GET`. A `toAppError` (or the converter that owns this mapping) row with 25 slots: 20 listed, total 25. A 404 problem body has no `stranded_slots` member (raw JSON).
   Missing: the 409 has no slot list.
4. A capacity cut to exactly the booked count is accepted; one below is refused 409 as in Must 3.
   Test: two bookings in one slot; capacity 2 accepted, then capacity 1 refused.
5. `DELETE /v1/rooms/{id}` by the admin answers 204 with no body when no slot not yet started holds a confirmed booking; afterwards the room is absent from `GET /v1/rooms`, `GET /v1/rooms/{id}` is 404, a new room may take its name, and its bookings stay in the booker's `GET /v1/me/bookings` with the room name. With a future confirmed booking it answers 409 `room_has_future_bookings` and the room stays.
   Test: rows in the room change positive and negative files. For the history row, the booking's slot must have started by the delete: build that rig with a clock the test advances past the slot start between booking and deleting.
6. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Rooms, API routes, HTTP server) holds the rules.

Change map:
- Responsibility: `server/rest/rooms.go` gains the two routes and handlers; `problem.go` gains `EditStrandsBookings` and `RoomHasFutureBookings`, the sentinel row for `booking.ErrRoomHasFutureBookings`, the two extension members on `ProblemDetails` (left out of the JSON when empty), and the one converter from `*booking.EditStrandsBookingsError` to an `*AppError` carrying the slots formatted in the configured zone. That conversion needs the zone, which `toAppError` does not have: the replace handler calls the converter, and it lives in `problem.go` beside the other mappings.
- Dependency: `rest -> booking`, as listed.
- Boundary: stranded instants become RFC 3339 text in the configured zone here, through `formatInstant`.
- Seam: `rest.NewHandler` through `httptest` on the rooms rig; the converter from a package test.
- Reuse: `registerRoomRoutes`, `createRoom`'s decoding and `toRoomInput`, `toRoomResponse`, `requireCaller`, `requireAdmin`, `newAppError`, `sentinelProblems`, `formatInstant` (`server/rest`); the rooms and bookings test rigs and helpers; `booking.Service.ReplaceRoom`, `DeleteRoom`, `booking.EditStrandsBookingsError`, `booking.ErrRoomHasFutureBookings`.

Function plan, in fill order:

```go
func replaceRoom(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body roomRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		input, err := toRoomInput(body)
		if err != nil {
			return err
		}
		room, err := deps.Booking.ReplaceRoom(r.Context(), booking.RoomID(r.PathValue("id")), input)
		if err != nil {
			return strandedSlotsAppError(err, deps.Location)
		}
		return writeJSON(w, http.StatusOK, toRoomResponse(room, deps.Location))
	}
}
```

- `strandedSlotsAppError(err error, location *time.Location) error`: an `*booking.EditStrandsBookingsError` becomes the 409 `*AppError` of Must 3; any other error is returned unchanged.
- `deleteRoom(deps Dependencies) apiHandler`: calls `DeleteRoom`, answers 204.
- `registerRoomRoutes` gains `PUT /v1/rooms/{id}` and `DELETE /v1/rooms/{id}` behind the admin chain.

Tests: positive and negative files for room changes over HTTP; extend the booking problem rows.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Room edits that would strand existing bookings are refused." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
