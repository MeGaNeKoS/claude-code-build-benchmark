# Brief: E06/S06/T01 Export tests

## Must

1. Each test below is in `tests/export/`, in `export_positive_test.go` and `export_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/export/...` and in one `go test -race ./tests/export/...` run before the report. Cases differing only in input and expected result are rows of one test. Every body is read with `encoding/csv`; a test never compares CSV text by hand.

The default clock is Monday 2027-01-04 08:00 Berlin. The route is `GET /admin/exports/bookings.csv`. State is built through the API. Sessions last 24 hours on the stand-in clock, so a test that moves the clock past that signs in again.

### Tests

2. Headers and contents.
   Test: rooms `Atrium` and `Board`, capacity 2, open 8 to 18 Monday to Friday. On tuesday 2027-01-05, A books Atrium 10:00, B books Board 09:00, C books Atrium 11:00 and cancels it 5 minutes later; Board 09:00 is filled by D and W joins its waitlist. The admin's export `from=2027-01-05&to=2027-01-05` is 200 with `Content-Type` `text/csv; charset=utf-8` and a `Content-Disposition` that `mime.ParseMediaType` reads as disposition `attachment` with parameter `filename` equal to `bookings-2027-01-05-2027-01-05.csv` (quoting around a token is optional, so the test does not compare the header text). The first record is `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`; then exactly the four bookings: each with its id, room name, slot start and end in RFC 3339 Berlin, the booker's email, `confirmed` with an empty `cancelled_at`, or `cancelled` with `cancelled_at` the cancel time; `created_at` the booking time. W appears in no record.
   Missing: dropping cancelled bookings loses C's row; exporting waitlist entries adds W.
3. Row order.
   Test: on one day, Board 09:00 by A, Atrium 10:00 by B then by C (clock advanced one minute between), Atrium 09:00 by D: the records are D Atrium 09:00, A Board 09:00, B Atrium 10:00, C Atrium 10:00.
   Missing: ordering by id gives A first; ordering without room name puts Board before Atrium at 09:00 only by chance of id, which the setup prevents.
4. Inclusive local date range.
   Test: a room open 0 to 24 every day; bookings at `2027-01-04T23:00+01:00`, `2027-01-05T00:00+01:00`, `2027-01-05T23:00+01:00`, `2027-01-06T00:00+01:00`. Export `from=2027-01-05&to=2027-01-05` holds exactly the middle two; `from=2027-01-04&to=2027-01-06` holds all four; a range with no bookings holds the header record only.
   Missing: UTC day bounds move the 00:00 booking to the previous day; an exclusive `to` drops 2027-01-05 23:00.
5. Room filter and a deleted room.
   Test: A books Atrium tuesday 10:00, B books Board tuesday 10:00; with the clock at tuesday 10:30 the admin deletes Atrium (204). `room_id` of Atrium exports only A's booking with room `Atrium`; `room_id` of Board only B's; no filter both.
   Missing: looking the room up among active rooms answers 404 for Atrium; ignoring the filter exports both.
6. Formula guard, rows, each a room created through the API with that name and one booking in it, its `room` cell read back by the CSV parser: `=SUM(A1)` gives `'=SUM(A1)`; `+1` gives `'+1`; `-1` gives `'-1`; `@x` gives `'@x`; `Plain` gives `Plain`. A booker signed up as `=a@example.test`, if sign up accepts it, has the email cell `'=a@example.test`; if sign up refuses it, the report says so and the row is dropped. Tab and carriage return prefixes cannot reach a cell through the API (room names are trimmed) and are not covered.
   Missing: without the guard the cells read back unprefixed.
7. Quoting round trip.
   Test: a room named `a, "b"` followed by a newline and `c` (the name is trimmed only at its ends) has its `room` cell read back as exactly that name, and the record has 8 fields.
   Missing: writing cells without `encoding/csv` splits the record.
8. Fall back day.
   Test: a room open 0 to 24 every day; with the clock moved to 2027-10-30 08:00, bookings at `2027-10-31T02:00:00+02:00` and `2027-10-31T02:00:00+01:00`; export `from=2027-10-31&to=2027-10-31` holds both, the `+02:00` one first, their `slot_end` cells `2027-10-31T02:00:00+01:00` and `2027-10-31T03:00:00+01:00` in that order.
   Missing: stepping local hours merges or drops one 02:00 booking.
9. Range length, rows: `from=2028-01-01&to=2028-12-31` (366 days) is 200; `from=2027-01-01&to=2028-01-01` (366 days) is 200; `from=2027-01-01&to=2028-01-02` (367 days) is 422 `export_range_too_long`.
   Missing: an exclusive count accepts 367; a limit of 365 refuses the first two.
10. Refusals, rows: `from` missing, `from=2027-02-30`, `from=2027-1-5` are 400 `invalid_field` with field `from`; `to` missing and `to=x` 400 `invalid_field` field `to`; `room_id=abc` 400 `invalid_field` field `room_id`; `room_id` 999, 0 and `-1` 404 `room_not_found`; `from=2027-01-06&to=2027-01-05` 400 `invalid_field` field `to`; a member is 403 `forbidden`; no token is 401; `POST` is 405 with `Allow: GET, HEAD`.
    Missing: without each check its row is 200 or another code.
11. Order, rows, each failing two checks, the first in the feature brief's order winning: a member with `from=2027-02-30` is 400 field `from`; a member with `room_id=abc` is 400 field `room_id`; a member with `from` after `to` is 403; `from` after `to` with 400 days between is 400 field `to`; 367 days with `room_id=999` is 422 `export_range_too_long`.
    Missing: reordered checks change these codes.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S06-export-tests/T01-export-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules and their order are in `backlog/E04-export/S01-csv-export/T01-export-bookings.brief.md`. A stream that breaks after the first byte is not covered. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
