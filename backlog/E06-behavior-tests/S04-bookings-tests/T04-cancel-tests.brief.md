# Brief: E06/S04/T04 Cancel tests

## Must

1. Each test below is in `tests/bookings/`, in `cancel_positive_test.go` and `cancel_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/bookings/...` and in one `go test -race ./tests/bookings/...` run before the report.

### Tests

2. Cancel by the owner.
   Test: A books tuesday 10:00; with the clock advanced 5 minutes, `POST /bookings/{id}/cancel` is 200 with the booking body, `status` `cancelled`, `cancelled_at` equal to the clock in RFC 3339 Berlin, `created_at` unchanged; the `bookings` row reads `cancelled` with `cancelled_at` set (the row is kept).
   Missing: deleting the row leaves no row; without the timestamp `cancelled_at` is null.
3. Seat and hour freed.
   Test: capacity 1; A books 10:00; B's booking there is 409 `slot_full`; A cancels; the day view shows 0 taken; B books 201; A can then book 10:00 in another room (201).
   Missing: counting cancelled bookings keeps B refused and A `already_booked_that_hour`.
4. Leaves my bookings.
   Test: after the cancel, A's `GET /me/bookings` does not list it.
   Missing: without the status filter it is listed.
5. Not the owner, rows: B cancelling A's booking, the admin cancelling A's booking, id 999, id 0, id `abc` are 404 `booking_not_found`; A's booking stays `confirmed` after each.
   Missing: without the owner check B's and the admin's rows are 200.
6. Already cancelled.
   Test: a second cancel by A is 409 `booking_cancelled`; `cancelled_at` in the row is unchanged.
   Missing: without the state rule the second is 200 and moves `cancelled_at`.
7. Started, rows: with the clock at exactly tuesday 10:00, and at 10:30, A's cancel is 422 `slot_started` and the booking stays `confirmed` in A's list.
   Missing: `now > start` instead of `now >= start` makes the first row 200.
8. Order.
   Test: a cancelled booking whose slot has started is 409 `booking_cancelled`, not `slot_started`.
   Missing: swapped checks give 422.
9. No token is 401; `GET /bookings/{id}/cancel` is 405 with `Allow: POST`.
   Missing: without the route guard, 200 or 404.
10. Race.
    Test: A sends two cancels of the same booking at once: one 200, one 409 `booking_cancelled`; the row is `cancelled` once.
    Missing: a read and write outside one transaction gives two 200.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S04-bookings-tests/T04-cancel-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Promotion of waiters on cancel is held by `tests/waitlist` later; do not test it here. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
