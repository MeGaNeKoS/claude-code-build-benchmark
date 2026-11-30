# S03 Rooms tests

As the maintainer, I can change room code and know at once if creating, editing or deleting a room broke, or stranded a booking.

## Acceptance criteria

- `go test -race ./tests/rooms/...` passes.
- Every criterion of E03/S01/T01 and E03/S04/T01 and T02 is held by a test that fails when that behavior is gone.
