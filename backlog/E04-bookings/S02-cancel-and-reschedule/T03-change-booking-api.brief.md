# Brief: E04/S02/T03 Change booking API

## Must

1. The booking response shape gains `cancelled_at`: RFC 3339 in the configured zone once cancelled, `null` while confirmed. `POST /v1/bookings`, and both routes below, answer with that one shape. This changes the create response; `TestCreateBookingAnswers201WithEveryField` held the old shape and gains `cancelled_at: null`.
2. `POST /v1/bookings/{id}/cancel` by the booking's owner before its start answers 200 with the booking, `state` `cancelled` and `cancelled_at` the clock's instant; `GET /v1/me/bookings` then lists it cancelled. No body is read.
   Test: `httptest` on the rooms rig with an advanceable clock; a member books, then cancels; observe every field and the listing.
   Missing: 404, the route does not exist.
3. Cancel refusals: at or after the start 422 `slot_started`; a cancelled booking 409 `booking_cancelled`; another person's booking or an unknown ID 404 `booking_not_found`; no token 401.
   Test: rows in the change booking negative file; the started row advances the rig clock to the slot start.
4. A cancelled booking's seat is free for a new booking at once: in a capacity 1 room, after the cancel, a second member's `POST /v1/bookings` for that slot answers 201.
5. `POST /v1/bookings/{id}/reschedule` by the owner with `{"room_id","start"}` answers 200 with the booking at the new room and start, the same ID and `created_at`. A move to the same hour in another room is accepted.
   Test: a member books 10:00 in room A, moves to 11:00 in A, then to 11:00 in room B; observe each response and `GET /v1/me/bookings`.
6. Reschedule refusals, each leaving the booking's room and start unchanged on `GET /v1/me/bookings`: the same room and start 422 `reschedule_unchanged`; a full target 409 `slot_full`; another person's or unknown booking 404 `booking_not_found`; a cancelled booking 409 `booking_cancelled`; a started booking 422 `slot_started`; an unknown target room 404 `room_not_found`; a target off the hour, closed, started, or too far ahead with the booking codes; the body checks of `POST /v1/bookings` (422 `invalid_instant` or `required`, 400 for a malformed body).
   Test: rows in the change booking negative file, each reading the booking back.
   Missing: a refused move changes the booking.
7. The three new codes come from the booking sentinels through `toAppError`: `booking_not_found` 404, `booking_cancelled` 409, `reschedule_unchanged` 422.
   Test: `toAppError` rows in the booking problem test.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Bookings, API routes) holds the rules.

Change map:
- Responsibility: `server/rest/bookings.go` gains the two routes and handlers, and `bookingResponse` gains `cancelled_at`; `problem.go` gains the three codes and sentinel rows. If `bookings.go` would pass 1000 lines, the two handlers go to a new `booking_changes.go` instead.
- Dependency: `rest -> booking`, as listed.
- Boundary: as in the booking routes: `bookingTarget` reads the body, `formatInstant` and `optionalInstant` write instants.
- Seam: `rest.NewHandler` through `httptest` on the rooms rig (`newRoomsRigAt` for the clock); `toAppError` rows.
- Reuse: `registerBookingRoutes`, `requestCaller`, `decodeJSON`, `bookingTarget`, `toBookingResponse`, `optionalInstant`, `writeJSON`, `sentinelProblems` (`server/rest`); the rooms and bookings test rigs and helpers; `booking.Service.CancelBooking`, `RescheduleBooking`, `booking.BookingID`, the three sentinels.

Function plan, in fill order:

```go
func rescheduleBooking(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		caller, err := requestCaller(r)
		if err != nil {
			return err
		}
		var body bookingRequest
		if err := decodeJSON(r, &body); err != nil {
			return err
		}
		roomID, start, err := bookingTarget(body)
		if err != nil {
			return err
		}
		moved, err := deps.Booking.RescheduleBooking(r.Context(), caller, booking.BookingID(r.PathValue("id")), roomID, start)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusOK, toBookingResponse(moved, deps.Location))
	}
}
```

- `cancelBooking(deps Dependencies) apiHandler`: the same shape without a body, calling `CancelBooking`.
- `registerBookingRoutes` gains `POST /v1/bookings/{id}/cancel` and `POST /v1/bookings/{id}/reschedule` behind the signed in chain; ownership is the service's check.

Tests: positive and negative files for booking changes over HTTP.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
