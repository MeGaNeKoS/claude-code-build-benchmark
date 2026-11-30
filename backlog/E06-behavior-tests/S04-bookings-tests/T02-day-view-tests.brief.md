# Brief: E06/S04/T02 Day view tests

## Must

1. Each test below is in `tests/bookings/`, in `dayview_positive_test.go` and `dayview_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/bookings/...` and in one `go test -race ./tests/bookings/...` run before the report.

### Tests

2. Slots and seats.
   Test: a room of capacity 3 open tuesday 8 to 12; on tuesday 2027-01-05, A and B book 10:00, C books 11:00 then cancels it. A member's `GET /rooms/{id}/days/2027-01-05` is 200 with `room_id`, `date` `2027-01-05`, and exactly four slots 08:00, 09:00, 10:00, 11:00 in order, each with `start`, `end` (one hour later, RFC 3339 Berlin), `capacity` 3, and `seats_taken` 0, 0, 2, 0.
   Missing: counting cancelled bookings gives 11:00 a 1; ignoring opening hours lists 24 slots.
3. Bookers only for the admin.
   Test: for the same day, the admin's body lists `bookers` on every slot, `[A, B]` in booking order at 10:00 and `[]` elsewhere; the member's body has no `bookers` key on any slot and contains neither A's nor B's email anywhere.
   Missing: without the admin rule the member sees emails, or the admin sees none.
4. Closed weekday.
   Test: the same room on wednesday 2027-01-06 is 200 with `"slots": []`.
   Missing: treating a missing weekday as open lists slots.
5. Day boundaries.
   Test: a room open 0 to 24 every day; bookings at `2027-01-05T23:00+01:00` and `2027-01-06T00:00+01:00`; the day view of 2027-01-05 shows `seats_taken` 1 only at 23:00, and that of 2027-01-06 shows 1 only at 00:00.
   Missing: bounds in UTC instead of local time put both bookings on the wrong day.
6. DST days, rows, the same room: `2027-10-31` has 25 slots with both `2027-10-31T02:00:00+02:00` and `2027-10-31T02:00:00+01:00`; `2027-03-28` has 23 slots and none starting at a local 02:00. With the clock at 2027-10-30 08:00, one booking in each 02:00 instance shows `seats_taken` 1 on each of the two slots.
   Missing: stepping local hours instead of absolute hours gives 24 slots on both days and merges the 02:00 counts.
7. Refusals, rows: dates `2027-02-30`, `2027-1-5`, `20270105` are 400 `invalid_field` with field `date`; room 999, room 0 and a deleted room 404 `room_not_found`; no token 401; `POST /rooms/{id}/days/2027-01-05` 405 with `Allow: GET, HEAD`. A past date (2026-12-01) is 200.
   Missing: without date validation the unreal date normalizes to March and answers 200.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S04-bookings-tests/T02-day-view-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
