# S04 Bookings tests

As the maintainer, I can change booking code and know at once if a booking is refused wrongly, accepted wrongly, counted wrongly, or ends in the wrong state, alone or under concurrent requests.

## Acceptance criteria

- `go test -race ./tests/bookings/...` passes.
- Every criterion of E03/S02/T01 to T05 is held by a test that fails when that behavior is gone.
- A booking's states are held end to end: `confirmed` at creation and after a reschedule, `cancelled` with `cancelled_at` after a cancel, and no request moves a cancelled booking anywhere.
