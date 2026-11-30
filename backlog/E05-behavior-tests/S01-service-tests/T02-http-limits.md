---
status: done
owner: implementer-repo
depends_on: [E05/S01/T01]
---

# T02 HTTP limits tests

## Done when

- `tests/server/http_limits_positive.rs` and `tests/server/http_limits_negative.rs` exist, and `cargo test --test server` passes in the foreground.
- Tests show the answers E01/S01/T02 gives for an unknown path (404), a known path with the wrong method (405), and a body over 64 KiB (413), each `application/problem+json` with every field it names and `errors` as `[]`, and that a body of exactly 64 KiB is not refused for its size.
- A test marked slow shows that a client that does not finish its headers is disconnected after 10 seconds, and a client that finishes them is served.
