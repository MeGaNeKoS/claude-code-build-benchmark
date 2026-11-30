# S02 Accounts tests

As the maintainer, I can change the accounts code and know at once if sign up, sessions, the sign in limit, or the admin account broke.

## Acceptance criteria

- `go test -race ./tests/accounts/...` passes.
- Every criterion of E02/S01/T01 to T04 that a caller can observe is held by a test that fails when that behavior is gone.
