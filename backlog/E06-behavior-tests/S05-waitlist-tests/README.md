# S05 Waitlist tests

As the maintainer, I can change waitlist code and know at once if an entry is refused wrongly, promoted to the wrong person, or ends in the wrong state, alone or under concurrent cancels.

## Acceptance criteria

- `go test -race ./tests/waitlist/... ./tests/housekeeping/...` passes.
- Every criterion of E03/S03/T01 to T03 is held by a test that fails when that behavior is gone.
- An entry's states are held end to end: `waiting` at join, then exactly one of `promoted`, `skipped` or `expired`, with `ended_at` set; an ended entry never changes again (housekeeping does not expire a promoted or skipped entry, and a later freed seat does not promote it).
