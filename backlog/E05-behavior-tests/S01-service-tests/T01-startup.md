---
status: done
owner: implementer-repo
depends_on: [E03/S03/T02]
---

# T01 Startup tests

## Done when

- `tests/server/startup_positive.rs` and `tests/server/startup_negative.rs` exist, with the code that starts the binary and talks to it, and `cargo test --test server` passes in the foreground.
- A test shows that a start on a database file that does not exist creates it with every migration applied and serves, and that a second start on the same file serves with the data of the first.
- A test shows that `TICKET_DESK_BIND` set to an address makes the service listen there.
- A test shows that `TICKET_DESK_BIND` set to text that is not an address, and `TICKET_DESK_DATABASE_PATH` set empty, each exit nonzero before listening with a message naming the variable; and that a database path inside a directory that does not exist exits nonzero with a message naming that path.
- Every test starts its own process on its own database file and stops it on every exit, a failed assertion included.
