# Brief: E06/S04/T01 Book a slot tests

## Must

1. Each test below is in `tests/bookings/`, in `book_positive_test.go` and `book_negative_test.go` (the races may take their own pair, `bookrace_positive_test.go` and `bookrace_negative_test.go`, if that reads better), built on `tests/harness`, and passes in `go test ./tests/bookings/...` and in one `go test -race ./tests/bookings/...` run before the report. Cases differing only in input and expected result are rows of one test. The stand-in clock starts at Monday 2027-01-04 08:00 Berlin unless a test sets it.

### Tests

2. Booking created.
   Test: a member's `POST /bookings` with `{"room_id":<id>,"slot_start":"2027-01-05T10:00:00+01:00"}` is 201 with a positive `id`, the room id and name, `slot_start` and `slot_end` (11:00) in RFC 3339 Berlin, `status` `confirmed`, `created_at` equal to the clock, `cancelled_at` null. The same instant sent as `2027-01-05T09:00:00Z` books the same slot (shown by a second account: the day view counts 2 at 10:00).
   Missing: without converting to the system zone the Z form lands on another slot or is refused off grid.
3. Timing boundaries, rows: `08:00` today (equal to now) 422 `slot_started`; `07:00` today 422 `slot_started`; `09:00` today 201; `2027-02-03T08:00+01:00` (exactly 30 calendar days) 201; `2027-02-03T09:00+01:00` 422 `slot_beyond_horizon`.
   Missing: without each rule its row flips; `now >= slot` versus `now > slot` decides the first row.
4. Grid, rows: `10:30`, `10:00:01`, `10:00:00.5` local are 422 `slot_not_on_grid`; `2027-01-05T09:30:00Z` (10:30 Berlin) too.
   Missing: without the grid check these are 201.
5. Opening hours, rows, room open monday to friday 8 to 20: tuesday 08:00 201; tuesday 19:00 201; tuesday 20:00 422 `outside_opening_hours`; tuesday 07:00 422; saturday 10:00 (closed day) 422.
   Missing: an off by one at close or open flips a row; without the check the closed day is 201.
6. Room refusals, rows: room 999, room 0, and a deleted room are 404 `room_not_found`.
   Missing: the deleted row is 201 without the state filter.
7. Refusal order, rows: an off grid start in a deleted room is `slot_not_on_grid`; a started slot in an unknown room is `slot_started`; a beyond horizon slot outside opening hours is `slot_beyond_horizon`; an unknown room at a closed hour is `room_not_found`; a closed hour that the caller already holds elsewhere is `outside_opening_hours`; a full slot that the caller already holds in another room is `already_booked_that_hour`.
   Missing: a reordered check changes the code of its row.
8. Seats and the person's hour.
   Test: capacity 2: two members book 201, a third gets 409 `slot_full`; a member with a booking at that hour in room A gets 409 `already_booked_that_hour` in room B; after the member cancels their room A booking, booking room B at that hour is 201; after one of the two cancels in the full slot, the third member's booking is 201.
   Missing: counting cancelled bookings leaves the last two refused.
9. Body errors, rows: `slot_start` `tomorrow` 400 `invalid_field` field `slot_start`; missing `room_id`, `room_id` `"1"`, an unknown field 400 `invalid_request`; no token 401; `GET /bookings` 405 with `Allow: POST`.
   Missing: without strict parsing the rows reach other codes.
10. Race, capacity 1.
    Test: 10 members send a booking for the same slot at once: exactly one 201, nine 409 `slot_full`, and the day view shows 1 seat taken.
    Missing: a count and insert outside one write transaction lets more than one through.
11. Race, capacity 5.
    Test: 10 members at once: exactly five 201 and five `slot_full`; the day view shows 5.
    Missing: as Must 10.
12. Race, one person two rooms.
    Test: one member sends the same hour to two rooms at once: one 201, one 409 `already_booked_that_hour`; `GET /me/bookings` lists one booking at that hour.
    Missing: without the per person check in the transaction and the unique index both are 201.
13. DST, rows with the clock at 2027-10-30 08:00 and a room open 0 to 24 every day: `2027-10-31T02:00:00+02:00` and `2027-10-31T02:00:00+01:00` by two different members are both 201 with `slot_end` `2027-10-31T02:00:00+01:00` and `2027-10-31T03:00:00+01:00` respectively, and one member can hold both (they are different hours); with the clock at 2027-03-27 08:00, `2027-03-28T02:00:00+01:00` is 201 with `slot_start` `2027-03-28T03:00:00+02:00`.
    Missing: treating local wall time as the slot key merges the two fall back instances (the second is `already_booked_that_hour` for one member) or refuses them.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S04-bookings-tests/T01-book-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules are in `backlog/E03-scheduling/S02-bookings/T01-book-a-slot.brief.md`. Sessions last 24 hours on the stand-in clock: a test that moves the clock further signs in again. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
