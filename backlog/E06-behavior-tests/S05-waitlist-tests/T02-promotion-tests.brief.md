# Brief: E06/S05/T02 Promotion tests

## Must

1. Each test below is in `tests/waitlist/`, in `promotion_positive_test.go` and `promotion_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/waitlist/...` and in one `go test -race ./tests/waitlist/...` run before the report. Cases differing only in input and expected result are rows of one test.

The default clock is Monday 2027-01-04 08:00 Berlin; the slot S is tuesday 2027-01-05 10:00. "Hall" and "Shop" are rooms open 8 to 18 Monday to Friday. Waiters join in the order named, with the clock advanced one minute between joins, so `created_at` and id agree. An entry's state is read from `waitlist_entries` (status, `ended_at`) only once it has left `GET /me/waitlist`.

### Tests

2. Cancel promotes the earliest waiter.
   Test: Hall capacity 1; A books S; W1 then W2 join; with the clock advanced 5 minutes A cancels: 200, and the body is A's booking with `status` `cancelled` (the shape of every cancel). W1's `GET /me/bookings` holds a confirmed booking in Hall at S with `created_at` equal to the clock; W1's `GET /me/waitlist` is empty; W1's entry reads `promoted` with `ended_at` the clock; W2's entry is still `waiting` and listed; the day view shows 1 taken at 10:00.
   Missing: without promotion W1 has no booking and both stay `waiting`; ordering by id descending promotes W2.
3. Reschedule promotes into the slot it left, rows: A in Hall at S moves to Shop at S; A in Hall at S moves to Hall at 12:00. In both, W1, waiting for Hall at S, then holds a booking in Hall at S and reads `promoted`; the reschedule body describes A's moved booking.
   Missing: promoting into the new slot or not at all leaves W1 `waiting`; the same room row catches promotion keyed on room change only.
4. Skip, then promote.
   Test: Hall capacity 1; A books S; W1 then W2 join; W1 books Shop at S; A cancels: W1's entry reads `skipped` with `ended_at` set and W1 still holds only its Shop booking at that hour; W2 holds the Hall booking and reads `promoted`.
   Missing: without the skip rule W1 holds two bookings in one hour; stopping after a skip leaves W2 `waiting` and the seat free.
5. All skipped.
   Test: as Must 4 with Shop capacity 2, and after both joins W2 also books Shop at S (a waiter books another room after joining, since joining while holding the hour is refused): after A cancels, both entries read `skipped`, the Hall day view shows 0 taken at 10:00, and a later booking by C there is 201.
   Missing: promoting a skipped waiter fills the seat.
6. Two rooms, one hour.
   Test: Hall and Shop capacity 1; A books Hall at S and B books Shop at S; W joins Hall then Shop. A cancels: W holds Hall at S, its Hall entry `promoted`, its Shop entry still `waiting` and listed. B cancels: W's Shop entry reads `skipped`, Shop shows 0 taken, W still holds only the Hall booking.
   Missing: without the skip rule W holds both rooms in one hour.
7. An ended entry never changes.
   Test: after Must 2, W1 cancels its promoted booking: W1's entry still reads `promoted` with the same `ended_at`, W2 is promoted and reads `promoted`, W1 holds no booking at S.
   Missing: a promotion that picks any non expired entry re-promotes W1.
8. Cancel with no waiters leaves the slot free and writes no entry, and a cancel refused (B cancelling A's booking, 404 `booking_not_found`) promotes nobody: W1 stays `waiting`.
   Missing: promotion run before the refusal check books W1 on a refused cancel.
9. Race.
   Test: Hall capacity 3; A1, A2, A3 book S; W1, W2, W3, W4 join in that order; A1, A2 and A3 cancel at once. Repeated for 5 rounds on 5 slots: each round W1, W2, W3 hold one confirmed booking each at that slot, W4's entry is `waiting` and listed, the slot holds exactly 3 confirmed bookings (day view and a count of `bookings` rows with status `confirmed`).
   Missing: promotion reading outside the cancel's transaction gives a waiter two bookings or the slot 4.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S05-waitlist-tests/T02-promotion-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules are in `backlog/E03-scheduling/S03-waitlist/T02-promotion.brief.md`. Promotion on a capacity increase is held by `tests/rooms` already; expiry by housekeeping is the next task. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
