# Brief: E05/S02/T02 Sign in tests

## Must

1. `tests/accounts/sign_in_positive.rs` holds three tests: "Sign in issues a 24 hour token", "Only the digest is stored", and "Sign in deletes the account's expired sessions".
2. `tests/accounts/sign_in_negative.rs` holds two tests: "Wrong password and unknown email answer alike" and "Five failures lock the email".
3. Every test passes with `cargo test --test accounts`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added. `sha2` and `base64` from the crate's dependencies may be used.

## Tests

### Sign in issues a 24 hour token

Test: sign up, then `POST /v1/sessions` with the same email and password. It observes:
- 201, with body keys exactly `token` and `expires_at`.
- `token` is 43 characters of the base64url alphabet and decodes to 32 bytes.
- `expires_at` parses as RFC 3339 UTC and equals the new `sessions` row's `created_at` plus 24 hours. That `created_at` is within 60 seconds of the test's own clock.
- The token is accepted as `Authorization: Bearer <token>` on `GET /v1/tickets`, which answers 200.

Missing: a different lifetime fails the equality. A token that isn't stored fails the last request with 401.

### Only the digest is stored

Test: sign in, then read every `sessions` row of that account. It observes:
- One row's `token_digest` equals the base64url (no padding) SHA-256 of the token.
- No column of any row contains the token text.

Missing: a plain token stored as the key fails both assertions.

### Sign in deletes the account's expired sessions

Test: sign in twice. Date the first session's `expires_at` one minute in the past in the database, and leave the second as issued. Then sign in a third time. It observes:
- The first session's row is gone, and the second's and the third's remain.
- The first token now answers 401 `authorization_invalid` on `GET /v1/tickets`.

Missing: without `delete_expired_sessions`, the first row remains.

### Wrong password and unknown email answer alike

Test: sign up `known@example.com`. Then sign in as `known@example.com` with a wrong password, and as `nobody@example.com`. It observes:
- Both answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer`.
- The bodies are equal once `request_id` and `instance` are removed, with detail `The email or password is incorrect.`
- No `sessions` row was added.

Missing: a detail that names which part was wrong makes the bodies differ.

### Five failures lock the email

Test: sign up `locked@example.com` and `free@example.com`. Send five sign ins for `locked@example.com` with a wrong password, each answering 401. Then:
- A sixth for `locked@example.com` with the right password answers 429 `rate_limited`. Its `Retry-After` header is a whole number of seconds, greater than 0 and at most 900, and no session row is added.
- `free@example.com` with its right password answers 201.
- The process is stopped and started again on the same database. `locked@example.com` with the right password answers 201.

Missing:
- Without the lockout, the sixth answers 201.
- A lock keyed on something other than the email locks `free@example.com` too.
- A failure record kept in the database survives the restart, and the last request answers 429.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(accounts): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

These facts come from the code as built:
- `src/services/accounts/session.rs` sets 32 token bytes, 43 characters, a lifetime of 24 hours, and `digest` as the base64url (no padding) SHA-256.
- `src/services/accounts/service.rs` `sign_in` checks the lockout first, records a failure per email in memory, then deletes the account's expired sessions before inserting the new one.
- `src/services/accounts/sign_in_lockout.rs` allows 5 failures in 15 minutes.

### Change map

- **Responsibility.** `tests/accounts/` holds these tests.
- **Seam.** The `ticket-desk` binary over HTTP, and its database file for reading rows and dating them in the past.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test accounts` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
