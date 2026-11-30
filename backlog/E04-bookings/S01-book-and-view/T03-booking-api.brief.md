# Brief: E04/S01/T03 Booking API

## Must

1. `POST /v1/bookings` by any signed in caller with `{"room_id","start"}`, `start` an RFC 3339 instant with an offset, answers 201 with `{"id","room_id","start","end","state","created_at"}`; `start`, `end`, `created_at` are RFC 3339 in the configured zone; `end` is the start plus the slot length; `state` is `confirmed`.
   Test: `httptest` on the rooms rig (real services and stores, temporary database, clock `testStart`, zone +02:00); the admin creates a room with Monday 8 to 18; a member books `2026-11-30T10:00:00+02:00`; observe status and every field. Also the same start sent as `2026-11-30T08:00:00Z` books the same slot (a second member), observed by `start` reading `2026-11-30T10:00:00+02:00`.
   Missing: 404, the route does not exist.
2. Each booking refusal answers its status and code: unknown room 404 `room_not_found`; `slot_not_on_hour` 422; `slot_closed` 422; `slot_started` 422; `slot_too_far_ahead` 422; `already_booked_this_hour` 409; `slot_full` 409. The six new codes come from the booking sentinels through `toAppError`.
   Test: one row each over HTTP, in the booking negative file, on a room open every day 0 to 24 unless the row needs closed hours. The story's edges over HTTP, with the clock at `testStart` (2026-11-29 14:00 local): `2026-11-29T14:00:00+02:00` (the clock's instant) is refused `slot_started`; `2026-12-29T10:00:00+02:00` (today plus 30) is accepted; `2026-12-30T00:00:00+02:00` (today plus 31) is refused `slot_too_far_ahead`. The one second edge is not on the hour, so the service tests own it. A `toAppError` row for each of the six sentinels.
3. A `start` without an offset (`2026-11-30T10:00:00`), not a date and time at all, or absent answers 422 `validation_failed` with field `start`, code `invalid_instant`; an absent or empty `room_id` answers 422 with field `room_id`, code `required`; both problems are reported together when both apply; the service is not called. A body that is not JSON, or with an unknown member, answers 400 `request_invalid`.
   Test: rows in the booking negative file; observe status, `code`, and the `errors` list; observe no booking by the member's `GET /v1/me/bookings`.
4. `GET /v1/rooms/{id}/slots?date=YYYY-MM-DD` by any signed in caller answers 200 `{"room_id","date","slots":[...]}`, each slot `{"start","end","capacity","taken"}` in RFC 3339 in the configured zone. For the admin each slot also has `"bookings":[{"id","email"}]`, an empty list where none; for a member the `bookings` member is absent. Any valid date is accepted, past ones included.
   Test: a room with capacity 2 and Monday 8 to 18, two members booked at 10:00 on 2026-11-30; the member's view shows 10 slots with `taken` 2 at 10:00 and no `bookings` member anywhere (check the raw JSON); the admin's shows both bookings' IDs and emails at 10:00 and `[]` at 09:00. Unknown room: 404 `room_not_found`.
   Missing: the member's JSON has `bookings`.
5. On a rig in `Europe/Berlin`, a room open every day 0 to 24 lists 23 slots for `2026-03-29` and 25 for `2026-10-25`, with two slots whose `start` reads `02:00` local (`+02:00` and `+01:00`).
   Test: a rig built with that zone, in the day view positive file.
6. A `date` that is absent, not `YYYY-MM-DD`, or not a real date answers 422 `validation_failed` with field `date`, code `invalid_date`, without calling the service.
   Test: rows: absent, `2026-02-30`, `30-11-2026`, `2026-11-30T00:00`.
7. `GET /v1/me/bookings?from=&to=` by any signed in caller answers 200 `{"bookings":[...]}` with only the caller's bookings, cancelled included, by start; each `{"id","room_id","room_name","start","end","state","created_at","cancelled_at"}`, `cancelled_at` `null` while confirmed. Both parameters are optional; the service applies the defaults.
   Test: two members with bookings on 2026-11-30 and 2026-12-02; the first member's list with no parameters shows only theirs, in start order, with the room name and `cancelled_at` null; with `from=2026-12-01` only the 12-02 booking.
8. A `from` or `to` that is present but not a real `YYYY-MM-DD` answers 422 with field `from` or `to`, code `invalid_date`, both reported together when both are bad; `to` before `from` answers 422 with field `to`, code `before_from`; a range over 366 days answers 422 with field `to`, code `range_too_long`.
   Test: rows in the my bookings negative file; observe status, `code`, `errors`.
9. Every new field code has a detail in `fieldProblemDetails`: `invalid_instant`, `required`, `invalid_date`, `before_from`, `range_too_long`.
10. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Bookings, Hour grid, API routes, HTTP server) holds the rules.

Change map:
- Responsibility: `server/rest/` gains a new `bookings.go` with the three routes, their request and response shapes, and the parsing of `start`, `date`, `from`, `to`; `problem.go` gains the six problem codes, their sentinel rows, and the field details. `roomFieldErrors` serves every `booking.ValidationError` now; rename it `bookingFieldErrors`. `services/booking/booking.go` gains `func (b Booking) End() time.Time` (start plus `slotLength`), so the slot length stays in `booking`.
- Dependency: `rest -> booking`, as listed. No change in `cmd`: the booking service is already wired.
- Boundary: query and body text become `booking.LocalDate` (through `booking.ParseLocalDate`) and `time.Time` (through `time.Parse` with `time.RFC3339`) here; domain values become JSON here, instants through `formatInstant`.
- Seam: `rest.NewHandler` through `httptest` on the rooms rig; `toAppError` rows in a package test.
- Reuse: `apiHandler`, `decodeJSON`, `writeJSON`, `formatInstant`, `requireCaller`, `callerFrom`, `newAppError`, `newFieldError`, `sentinelProblems`, `registerRoomRoutes`, `NewHandler` (`server/rest`); the rooms rig `newRoomsRig`, `adminToken`, `memberToken`, `authorizedRequest`, `roomBody`, `mustSignUp`, `mustSignIn` (`server/rest` tests); `booking.Service` `Book`, `DayView`, `MyBookings`, `booking.ParseLocalDate`, `booking.ErrInvalidDate`, `booking.DaySlot`, `booking.SlotBooking`, `booking.BookingListing`, the six slot sentinels.

Function plan, in fill order:

```go
func registerBookingRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	mux.Handle("POST /v1/bookings", signedIn(createBooking(deps)))
	mux.Handle("GET /v1/rooms/{id}/slots", signedIn(roomDayView(deps)))
	mux.Handle("GET /v1/me/bookings", signedIn(myBookings(deps)))
}

func createBooking(deps Dependencies) apiHandler {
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
		created, err := deps.Booking.Book(r.Context(), caller, roomID, start)
		if err != nil {
			return err
		}
		return writeJSON(w, http.StatusCreated, toBookingResponse(created, deps.Location))
	}
}
```

- `requestCaller(r *http.Request) (accounts.Caller, error)`: the caller from `callerFrom`; none is a 500 `internal_error`, the same as `requireAdmin` treats it; reuse what `requireAdmin` does rather than writing it twice.
- `bookingTarget(body bookingRequest) (booking.RoomID, time.Time, error)`: Must 3, one `*AppError` with every field problem.
- `roomDayView`, `myBookings`: as `createBooking`; `roomDayView` reads `r.PathValue("id")` and `date` through `parseDateParam`; `myBookings` reads `from` and `to` as optional, passing nil when absent.
- `parseDateParam(values url.Values, name string) (booking.LocalDate, *FieldError)`, or the shape you find clearer, used for all three parameters; an absent required parameter and a bad one give the same `invalid_date`.
- `toBookingResponse`, `toDayViewResponse`, `toMyBookingsResponse`: adapt; the member's day view omits `bookings` (a nil slice with `omitempty`, or the shape you find clearer, as long as Must 4 observes it absent in the raw JSON and `[]` for the admin).
- `NewHandler` calls `registerBookingRoutes(mux, deps)`. The rig gains a way to be built in another zone for Must 5.

Tests: positive and negative files per behavior area: booking creation, day view, my bookings, and extend the booking problem rows.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "A booking that doesn't make sense is refused with a clear reason." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
