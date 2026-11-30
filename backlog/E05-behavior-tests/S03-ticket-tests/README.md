# S03 Ticket tests

As the owner of the service, I run `cargo test` and know every ticket rule holds once connected: who sees what, every state a ticket moves through, every refusal and its reason, the 7 day rule, and concurrent changes that cannot leave a ticket in the wrong state.

## Acceptance criteria

- `cargo test --test tickets` passes, run in the foreground, and each test in it fails when the behavior it covers is removed, as its brief states.
- The criteria of every task in E03 that a test can show deterministically are each covered by a test through the running binary.
- After each refused change, a test reads the ticket back and shows it unchanged; after each accepted change, it reads it back and shows the new state.
