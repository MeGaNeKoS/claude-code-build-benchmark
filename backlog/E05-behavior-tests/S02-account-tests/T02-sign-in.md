---
status: done
owner: implementer-repo
depends_on: [E05/S02/T01]
---

# T02 Sign in tests

## Done when

- `tests/accounts/sign_in_positive.rs` and `tests/accounts/sign_in_negative.rs` exist, and `cargo test --test accounts` passes in the foreground.
- Tests cover the criteria of E02/S01/T02 except timing and hash concurrency: the 201 body with `expires_at` 24 hours after issue, a token of at least 32 bytes base64url whose SHA-256 digest is the stored value and which is stored nowhere in plain form, `invalid_credentials` with the same body for a wrong password and an unknown email, and the deletion of the account's expired sessions on sign in.
- A test shows that after 5 failed sign ins for one email the next answers 429 `rate_limited` with `Retry-After` even with the right password, another email still signs in, and a restarted process lets the locked email sign in.
