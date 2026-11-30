# Brief: E06/S05/T01 Join waitlist tests

## Must

1. Each test below is in `tests/waitlist/`, in `join_positive_test.go` and `join_negative_test.go` (and `mywaitlist_positive_test.go`, `mywaitlist_negative_test.go` for Musts 8 to 10), built on `tests/harness`, and passes in `go test ./tests/waitlist/...` and in one `go test -race ./tests/waitlist/...` run before the report. Cases differing only in input and expected result are rows of one test.

The default clock is Monday 2027-01-04 08:00 Berlin. "Hall" is a room of capacity 1 open 8 to 18 Monday to Friday; "Shop" the same. A full slot is one where another account holds the seat. Sessions last 24 hours on the stand-in clock, so a test that moves the clock past that signs in again.

### Tests

2. Join a full slot.
   Test: B books Hall tuesday 10:00; A's `POST /waitlist` for it is 201 with exactly the keys `id`, `room_id`, `room_name`, `slot_start`, `slot_end`, `status`, `created_at`; `status` `waiting`, `room_name` `Hall`, `slot_start` and `slot_end` RFC 3339 Berlin one hour apart, `created_at` the clock; no other key (no position). The `waitlist_entries` row reads `waiting` with `ended_at` NULL.
   Missing: without the insert no row exists; a position field fails the key check.
3. Seats available, rows: Hall tuesday 10:00 with nobody booked is 409 `seats_available`; B books it, then cancels, and A's join is 409 `seats_available` again.
   Missing: counting cancelled bookings makes the second row 201.
4. Two rooms, one hour.
   Test: B books Hall and C books Shop at tuesday 10:00; A joins both: both 201; A's `GET /me/waitlist` lists both.
   Missing: treating a waiting entry as holding the hour refuses the second.
5. Refusals, rows, each leaving A with no new row in `waitlist_entries`: off grid (`10:30`) 422 `slot_not_on_grid`; a start equal to now and one before now 422 `slot_started`; a start after the 30 day horizon 422 `slot_beyond_horizon`; room 999, room 0 and a deleted room 404 `room_not_found`; a closed hour (Hall at 19:00) 422 `outside_opening_hours`; A holds a confirmed booking at that hour in Shop 409 `already_booked_that_hour`; A already waits for that room and slot 409 `already_waiting`.
   Missing: without each rule its row is 201 or another code.
6. Order, rows, each built so that two rules fail and the first in the feature brief's order wins: a deleted room at an off grid hour is `slot_not_on_grid`; a started slot in room 999 is `slot_started`; room 999 at a closed hour is `room_not_found`; Hall at 19:00 where A holds a 19:00 booking in a room open 8 to 22 is `outside_opening_hours`; A holds a booking at that hour and already waits (join first, then book that hour elsewhere) is `already_booked_that_hour`. The pair `already_waiting` before `seats_available` is not covered: every freed seat promotes the waiter in the same transaction, so a slot with a free seat and a waiting entry cannot be built through the API.
   Missing: reordered checks change these codes.
7. Body errors, rows: `slot_start` not RFC 3339 400 `invalid_field` with field `slot_start`; missing `room_id`, `room_id` `"1"`, an unknown field 400 `invalid_request`. No token is 401; `GET /waitlist` is 405 with `Allow: POST`.
   Missing: without strict parsing these reach other codes.
8. My waitlist.
   Test: on a capacity 1 Hall and Shop, B books tuesday 11:00 Hall, tuesday 09:00 Shop and wednesday 10:00 Hall; A joins tuesday 11:00 Hall, then wednesday 10:00 Hall, then tuesday 09:00 Shop; C also joins tuesday 11:00 Hall. A's `GET /me/waitlist` is 200 with exactly tuesday 09:00, tuesday 11:00, wednesday 10:00, each in the 201 shape with its join values; C's lists only its own; D, with none, gets `{"entries": []}`.
   Missing: without the account filter A sees C's entry; ordering by id puts tuesday 11:00 first.
9. Started slots leave the list.
   Test: A waits for tuesday 09:00 and 10:00; with the clock at tuesday 08:59:59 both are listed; at exactly 09:00 only 10:00; the row of 09:00 still reads `waiting` (housekeeping has not run).
   Missing: an inclusive bound keeps 09:00 at 09:00.
10. No token on `GET /me/waitlist` is 401; `POST /me/waitlist` is 405 with `Allow: GET, HEAD`.
11. Race.
    Test: A sends two joins for the same full slot at once, repeated for 10 rounds on 10 slots: each round gives one 201 and one 409 `already_waiting`, and one row for that slot.
    Missing: without the in transaction check and the unique index both are 201; without the backstop mapping the loser is a 500.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S05-waitlist-tests/T01-join-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules and their order are in `backlog/E03-scheduling/S03-waitlist/T01-join-waitlist.brief.md`. Promotion and housekeeping are later tasks; do not test them here. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
