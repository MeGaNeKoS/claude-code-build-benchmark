# S01 Service tests

As the owner of the service, I run `cargo test` and know the service starts from its config, answers unknown and malformed requests with problem responses, and traces each request.

## Acceptance criteria

- `cargo test --test server` passes, run in the foreground, and each test in it fails when the behavior it covers is removed, as its brief states.
- The criteria of E01/S01/T02 that a test can show deterministically are each covered by a test through the running binary.
