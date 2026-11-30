# Brief: E05/S02/T02 Promotion store, remaining tests

The store already loads the queue and writes the promotion inside the cancel, reschedule, and replace room transactions (accepted with E05/S02/T01). This brief adds the store task's remaining checks; production code changes only if a check fails.

## Must

1. A concurrent cancel and new booking for the freed seat end with the slot at most at capacity: in a full slot of capacity 1 with one eligible waiter, the holder cancels while another person books that slot, through `booking.Service` on the real store. Either the cancel commits first, promoting the waiter, and the booking returns `booking.ErrSlotFull`; or the booking runs first and returns `ErrSlotFull` on the full slot, then the cancel promotes the waiter. In every round the slot ends with exactly one confirmed booking, the waiter's.
   Test: 20 rounds on fresh rooms, each under a 10 s limit; after each, the confirmed count is 1 and it belongs to the waiter.
   Missing: a seat left free, or two confirmed bookings.
2. A forced failure after the promotion write rolls back the whole request, for each freeing path: cancel, reschedule away, and capacity raise. The failure comes after the promoted booking is inserted (an ended entry that does not exist is written after the bookings), and afterwards the freeing change, the promoted booking, and every end are absent.
   Test: one row per path in the promotion negative file of `repositories/booking`, extending the rows E05/S02/T01 already holds if they cover only some paths.
3. Over HTTP, a member's promoted booking shows in their `GET /v1/me/bookings` after another member cancels: member A fills a capacity 1 slot, member B joins its waitlist, A cancels; B's bookings list the slot `confirmed`, and B's waitlist entries show the entry `promoted`.
   Test: `httptest` on the rooms rig, in a promotion positive file of `server/rest`.
4. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject (`test(booking): ...` if only tests change), staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Waitlist: Promotion, Storage) holds the rules.

Change map:
- Responsibility: tests in `repositories/booking/` and `server/rest/`. A failing check that needs a production fix goes in the file that owns the behavior, and the report names it.
- Seam: `booking.Service` on `bookingrepo.New(db)`; `rest.NewHandler` through `httptest`.
- Reuse: `callsWithin`, `newBookingService`, `mustCreateRoom`, the waitlist and promotion test helpers (`repositories/booking`); the rooms, bookings, and waitlist test helpers (`server/rest`).

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
