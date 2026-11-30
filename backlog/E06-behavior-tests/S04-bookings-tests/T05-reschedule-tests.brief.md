# Brief: E06/S04/T05 Reschedule tests

## Must

1. Each test below is in `tests/bookings/`, in `reschedule_positive_test.go` and `reschedule_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/bookings/...` and in one `go test -race ./tests/bookings/...` run before the report. Cases differing only in input and expected result are rows of one test.

### Tests

2. Move.
   Test: A books Hall tuesday 10:00; `POST /bookings/{id}/reschedule` with Shop tuesday 14:00 is 200 with the same `id` and `created_at`, `room_id` and `room_name` of Shop, `slot_start` 14:00, `slot_end` 15:00, `status` `confirmed`; Hall's day view shows 0 at 10:00, Shop's 1 at 14:00; A's list holds only the moved booking.
   Missing: cancel and rebook gives a new id; not freeing the old seat leaves Hall at 1.
3. Same hour other room, and same room other hour, rows: Hall 10:00 to Shop 10:00 is 200; Hall 10:00 to Hall 12:00 is 200.
   Missing: counting the booking being moved as another booking at that hour makes the first row `already_booked_that_hour`.
4. Same slot.
   Test: Hall 10:00 to Hall 10:00 is 422 `same_slot`.
   Missing: without the rule it is 200 or `already_booked_that_hour`.
5. Refusals, rows, each followed by A's `GET /me/bookings` showing the booking unchanged (room, slot, status): off grid 422 `slot_not_on_grid`; a start at or before now 422 `slot_started`; beyond 30 days 422 `slot_beyond_horizon`; room 999 and a deleted room 404 `room_not_found`; a closed hour 422 `outside_opening_hours`; an hour where A holds another booking 409 `already_booked_that_hour`; a full slot 409 `slot_full`.
   Missing: a move written before its checks leaves the booking changed after a refusal.
6. Booking refusals, rows: B on A's booking, the admin on A's booking, id 999 and `abc` are 404 `booking_not_found`; a cancelled booking 409 `booking_cancelled`; with the clock at A's slot start, 422 `slot_started`.
   Missing: without the owner check B's row is 200.
7. Body errors, rows: `slot_start` not RFC 3339 400 `invalid_field` field `slot_start`; missing `room_id`, unknown field 400 `invalid_request`.
   Missing: without strict parsing they reach other codes.
8. Order, rows: a cancelled booking moved off grid is `booking_cancelled`; a started booking moved into a full slot is `slot_started`; a same slot request where that slot is full (capacity 1, A's own booking in it) is `same_slot`, not `slot_full`.
   Missing: reordered checks change these codes.
9. No token is 401; `GET /bookings/{id}/reschedule` is 405 with `Allow: POST`.
10. Race, last seat.
    Test: capacity 1 slot S free; A and B each hold a booking elsewhere and send a reschedule into S at once: one 200, one 409 `slot_full`; the loser's booking is unchanged in their list; S shows 1 taken.
    Missing: checks outside the transaction let both move and S holds 2.
11. Race, reschedule against booking.
    Test: capacity 1 slot S free; A reschedules into S while C books S, at once: exactly one succeeds; S shows 1 taken; whoever lost keeps their previous state (A's booking unchanged, or C without a booking).
    Missing: as Must 10.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S04-bookings-tests/T05-reschedule-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules and order are in `backlog/E03-scheduling/S02-bookings/T05-reschedule.brief.md`. Promotion on reschedule is held by `tests/waitlist` later. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
