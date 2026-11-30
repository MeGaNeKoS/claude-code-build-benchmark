# Brief: E06/S03/T02 Edit room tests

## Must

1. Each test below is in `tests/rooms/`, in `edit_positive_test.go` and `edit_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/rooms/...` and in one `go test -race ./tests/rooms/...` run before the report. Cases differing only in input and expected result are rows of one test. Add booking and waitlist helpers to `tests/harness` for later tasks. The default stand-in clock is Monday 2027-01-04 08:00 Berlin; slots below are on later days within 30 days.

### Tests

2. Whole replacement.
   Test: a room `Hall`, capacity 2, open monday and tuesday 8 to 20, is edited with `PUT /rooms/{id}` to `{"name":"Big hall","capacity":4,"opening_hours":{"tuesday":{"open":9,"close":12}}}`: 200 with that body, monday `null`; `GET /rooms/{id}` returns the same.
   Missing: merging instead of replacing keeps monday open.
3. Refusals before the room, rows: an invalid field (capacity 0, name of 101 characters, hour 25) is 400 `invalid_field` naming it; `capacity` missing and an unknown field are 400 `invalid_request`; a member with a valid body is 403 `forbidden`; a member with capacity 0 is 400 `invalid_field`, not 403; no token is 401; ids 999, 0, `abc` and a deleted room are 404 `room_not_found`. The room reads back unchanged after each.
   Missing: without each check its row is 200.
4. Names.
   Test: with rooms `Hall` and `Shop`, renaming `Shop` to `HALL` is 409 `room_name_taken` and `Shop` reads back unchanged; renaming `Hall` to `HALL` is 200; after a room `Old` is deleted, renaming `Shop` to `old` is 200.
   Missing: without the check the first is 200; without excluding the room itself the second is 409; counting deleted rooms makes the third 409.
5. Capacity cut that strands.
   Test: a room of capacity 3 with two confirmed bookings at 11:00 on a future day, one at 12:00, and two at 11:00 on a later day; editing to capacity 1 is 409 `room_edit_strands_bookings` whose detail contains the earlier day's 11:00 slot in RFC 3339 Berlin and not the later one; `GET /rooms/{id}` is unchanged. Editing to capacity 2 is 200.
   Missing: without the check the cut is 200 and the slot holds more bookings than seats; naming the latest slot puts the later day in the detail.
6. Hours change that strands.
   Test: a booking at 09:00 on a future wednesday; editing wednesday to 10 to 20 is 409 with that slot in the detail and the room unchanged; closing wednesday entirely is 409 too; editing it to 9 to 20 is 200.
   Missing: without the check the edit is 200 and the booking sits outside opening hours.
7. Bookings that do not count, rows: a booking that the owner cancelled, a booking whose slot the clock has passed (clock advanced past its end), and a booking whose slot is in progress (clock inside it) do not block a cut to capacity 1 or an hours change closing their slot.
   Missing: counting cancelled or started bookings refuses those edits.
8. Capacity increase promotes.
   Test: capacity 1 with a booking by A at a future slot; B, C and D join its waitlist in that order (clock advanced one minute between joins); C then books that hour in another room. Editing to capacity 3 is 200; B and D each hold a confirmed booking in that slot (`GET /me/bookings`); C's entry reads `skipped` and B's and D's `promoted` in `waitlist_entries`; the day view shows 3 seats taken. An edit that keeps capacity 1 with waiters promotes nobody.
   Missing: without promotion on increase the seats stay free and the entries `waiting`; without the skip rule C gets the seat and holds two bookings that hour.
9. `POST /rooms/{id}` is 405 with `Allow: GET, HEAD, PUT, DELETE`.
10. Race, capacity cut against booking.
    Test: 10 rounds, each on a fresh room of capacity 2 holding one confirmed booking by A at a future slot: the admin's edit to capacity 1 and B's `POST /bookings` for that slot sent at once. Every round ends as either (edit 200, booking 409 `slot_full`, 1 confirmed booking) or (booking 201, edit 409 `room_edit_strands_bookings`, capacity still 2, 2 confirmed bookings). Never edit 200 with booking 201.
    Missing: a stranding check outside the edit's write transaction lets both succeed, leaving 2 bookings in a slot of capacity 1.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S03-rooms-tests/T02-edit-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules are in `backlog/E03-scheduling/S04-room-changes/T01-edit-room.brief.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
