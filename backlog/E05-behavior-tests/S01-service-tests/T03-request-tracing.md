---
status: done
owner: implementer-repo
depends_on: [E05/S01/T02]
---

# T03 Request tracing tests

## Done when

- `tests/server/request_tracing_positive.rs` and `tests/server/request_tracing_negative.rs` exist, and `cargo test --test server` passes in the foreground.
- Tests show the `X-Request-Id` rule of E01/S01/T02: a caller's value of 1 to 128 visible ASCII characters comes back unchanged; an empty value, one over 128 characters, and one with a character outside visible ASCII are replaced by a new UUID; a problem body's `request_id` equals the header.
- A test shows that each request writes one JSON line to the process's stdout with its method, path, status, latency, and request id.
