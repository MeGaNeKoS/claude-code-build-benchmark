---
status: done
owner: implementer-repo
depends_on: [E05/S02/T02]
---

# T03 Authentication tests

## Done when

- `tests/accounts/authentication_positive.rs` and `tests/accounts/authentication_negative.rs` exist, and `cargo test --test accounts` passes in the foreground.
- A test shows that a token from sign in is accepted on a route that needs one, for a customer and for the agent.
- Tests show the answers of E03/S01/T01 for no `Authorization` header (401 `authorization_required`), and for a malformed, unknown, or expired token (401 `authorization_invalid`), each with `WWW-Authenticate: Bearer`, the expired one made by dating the session's expiry in the past in the database.
