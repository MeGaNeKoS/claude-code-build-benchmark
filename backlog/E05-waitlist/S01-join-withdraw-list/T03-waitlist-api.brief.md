# Brief: E05/S01/T03 Waitlist API

## Must

1. `POST /v1/waitlist-entries` by any signed in caller with `{"room_id","start"}` answers 201 with the entry `{"id","room_id","start","end","state","joined_at","ended_at"}`: instants RFC 3339 in the configured zone, `end` the start plus the slot length, `state` `waiting`, `ended_at` `null`. The body is read and refused exactly as `POST /v1/bookings` reads it (`invalid_instant`, `required`, 400 for a malformed body).
   Test: `httptest` on the rooms rig; a room of capacity 1 that another member fills at tomorrow 10:00; a member joins; observe status and every field.
   Missing: 404, the route does not exist.
2. Join refusals answer: free seat 409 `slot_has_free_seats`; a booking that hour in any room 409 `already_booked_this_hour`; already waiting 409 `already_waiting`; unknown or deleted room 404 `room_not_found`; off the hour, closed, started, too far ahead with the booking codes.
   Test: one row each over HTTP in the waitlist negative file; `toAppError` rows for the two new join codes.
3. `POST /v1/waitlist-entries/{id}/withdraw` by the owner of a `waiting` entry answers 200 with it `withdrawn` and `ended_at` the clock's instant; another person's or an unknown ID 404 `entry_not_found`; an entry no longer waiting 409 `entry_not_waiting`. No body is read.
   Test: rows; the 409 row withdraws twice.
4. `GET /v1/me/waitlist-entries?from=&to=` answers 200 `{"entries":[...]}` with only the caller's entries in every state, by start, each the entry shape plus `room_name`, and no position member; `from` and `to` are read and refused exactly as `GET /v1/me/bookings` reads them.
   Test: two members' entries; the first member's list holds only theirs with room names; a raw JSON check finds no `position`; a bad `from` answers 422 `invalid_date`.
5. Booking a slot directly ends the person's waiting entries for that hour in other rooms: after the member waits for 10:00 in room B and books 10:00 in room A, their entries list shows the room B entry `dropped`.
6. Deleting a room ends its waiting entries: after the admin deletes a room, the waiting member's entry for that room shows `dropped`. The slot's booking blocks the delete while it lies ahead, so the test advances the rig clock past the slot start before deleting (the entry is still `waiting` then, since no expiry runs in the rig); cancelling the booking instead would promote the waiter once promotion exists.
7. The four new codes come from the booking sentinels through `toAppError`: `slot_has_free_seats` 409, `already_waiting` 409, `entry_not_found` 404, `entry_not_waiting` 409.
   Test: `toAppError` rows in the booking problem test.
8. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist, API routes) holds the rules.

Change map:
- Responsibility: a new `server/rest/waitlist.go` holds the three routes, their handlers, and the entry response shapes; `problem.go` gains the four codes and sentinel rows; `handler.go` registers the routes.
- Dependency: `rest -> booking`, as listed.
- Boundary: request text through `bookingTarget` and `rangeParams`; instants out through `formatInstant` and `optionalInstant`.
- Seam: `rest.NewHandler` through `httptest` on the rooms rig (`newRoomsRigAt` where a test advances the clock); `toAppError` rows.
- Reuse: `requestCaller`, `decodeJSON`, `bookingTarget`, `rangeParams`, `formatInstant`, `optionalInstant`, `writeJSON`, `sentinelProblems` (`server/rest`); the rooms, bookings, and booking change test helpers; `booking.Service` `JoinWaitlist`, `WithdrawEntry`, `MyWaitlistEntries`, `booking.WaitingEntry`, `booking.EntryListing`, `booking.EntryID`, `WaitingEntry`'s end through the same slot length `Booking.End` uses (give `WaitingEntry` an `End()` beside it if that is the clean way; the slot length stays in `booking`).

Function plan, in fill order:

```go
func registerWaitlistRoutes(mux *http.ServeMux, deps Dependencies) {
	signedIn := func(h http.Handler) http.Handler { return requireCaller(deps.Accounts, h) }
	mux.Handle("POST /v1/waitlist-entries", signedIn(joinWaitlist(deps)))
	mux.Handle("POST /v1/waitlist-entries/{id}/withdraw", signedIn(withdrawEntry(deps)))
	mux.Handle("GET /v1/me/waitlist-entries", signedIn(myWaitlistEntries(deps)))
}
```

- `joinWaitlist`, `withdrawEntry`, `myWaitlistEntries`: the same shapes as `createBooking`, `cancelBooking`, `myBookings`.
- `toEntryResponse(entry booking.WaitingEntry, location *time.Location) entryResponse`, `toMyEntriesResponse(listings []booking.EntryListing, location *time.Location) myEntriesResponse`: adapt.

Tests: positive and negative files for the waitlist over HTTP.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
