# S01 Test seam and service surface

As the maintainer, I can build the whole program in a test with a clock I control, and the service surface every route shares is held by tests.

## Acceptance criteria

- The program built in a test runs on a stand-in clock and job timer; the binary runs on the wall clock exactly as before.
- `go test -race ./tests/service/...` passes, and each criterion of E06/S01/T02 has a test that fails when its behavior is gone.
