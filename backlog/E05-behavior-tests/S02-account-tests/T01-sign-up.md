---
status: done
owner: implementer-repo
depends_on: [E05/S01/T03]
---

# T01 Sign up tests

## Done when

- `tests/accounts/sign_up_positive.rs` and `tests/accounts/sign_up_negative.rs` exist, and `cargo test --test accounts` passes in the foreground.
- Tests cover every criterion of E02/S01/T01: the 201 body, the trimmed lowercased email, `email_taken` in any letter case, each email and password rule at and past its limit with one `errors` entry per bad field, a body that is not JSON or lacks a field, and the stored `$argon2id$` hash.
- A test shows that a `role` field in the body still creates a customer.
- A test shows that two sign ups with the same email sent at once give exactly one 201 and one 409 `email_taken`, and one account row.
