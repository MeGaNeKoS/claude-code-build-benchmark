# Service and accounts tests

As the owner of the service, I can run one command and know that requests the service cannot accept, signing up, signing in, sessions, and the agent account created at startup behave as their tickets say.

## Acceptance criteria

- `npm test` runs every test in this story against the built program and exits 0.
- Each criterion of E01/S01/T02, E02/S01/T01, E02/S01/T02, and E02/S01/T03 that a caller can observe is asserted by a test.
- Each test fails when the behavior it covers is removed.
