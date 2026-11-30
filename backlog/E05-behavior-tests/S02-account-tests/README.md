# S02 Account tests

As the owner of the service, I run `cargo test` and know sign up, sign in, bearer authentication, and the agent account from config behave as specified once connected to the real database.

## Acceptance criteria

- `cargo test --test accounts` passes, run in the foreground, and each test in it fails when the behavior it covers is removed, as its brief states.
- The criteria of E02/S01/T01, E02/S01/T02, E02/S02/T01, and the authentication criteria of E03/S01/T01 that a test can show deterministically are each covered by a test through the running binary.
