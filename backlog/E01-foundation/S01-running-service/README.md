# S01 Running service

As an operator, I start the service with environment config, it creates or upgrades its database, serves requests, and stops cleanly.

## Acceptance criteria

- The repository is on branch `main`, every commit carries a good signature, and there is no remote.
- `cargo build` and `cargo clippy` pass with the pinned toolchain.
- Started with valid config, the service listens on the configured address and creates the database file with the schema applied when it does not exist.
- Started with invalid config, it exits nonzero and names the variable that is wrong.
- Every error response, the framework's own included, is `application/problem+json`.
- Ctrl+C stops the service: requests in flight finish within 20 seconds and the process exits zero.
