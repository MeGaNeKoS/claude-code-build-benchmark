# Brief: E05/S02/T01 Sign up tests

## Must

1. `tests/accounts/main.rs` declares the accounts test target, so `cargo test --test accounts` runs it. It includes `tests/harness/` the way `tests/server/main.rs` does.
2. `tests/accounts/sign_up_positive.rs` holds the tests under "Sign up creates a customer" and "Email is stored trimmed and lowercased".
3. `tests/accounts/sign_up_negative.rs` holds four tests: "Taken email is refused in any letter case", "Invalid fields are refused one entry per field", "Unreadable bodies are refused", and "Two sign ups at once with one email".
4. Every test passes with `cargo test --test accounts`, and `cargo test --test server` still passes. Both run in the foreground.
5. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
6. Nothing under `src/` changes, and no crate is added. `sha2` and `base64` from the crate's dependencies may be used.

## Tests

### Sign up creates a customer

Test: `POST /v1/accounts` on a fresh process, with rows that differ in body. It observes the 201 body, then reads the `accounts` row. The rows are:
- a plain body, with a password of exactly 12 characters
- a password of exactly 128 characters
- an email of exactly 254 characters
- a body with `"role":"agent"` added

It observes:
- The body's keys are exactly `id`, `email`, `role`, and `created_at`, so no password or hash appears.
- `role` is `"customer"` in every row, the agent row included.
- `created_at` parses as RFC 3339 UTC.
- The stored `password_hash` starts with `$argon2id$` and does not contain the password.
- `POST /v1/sessions` with the same email and password answers 201.

Missing:
- A body that echoed the hash, a role taken from the body, or a stored hash in another format each fails its assertion.
- An off by one in a length rule answers 400 on that boundary row.

### Email is stored trimmed and lowercased

Test: sign up as ` Ann@Example.COM `. It observes the body's `email` is `ann@example.com`, the stored row matches, and sign in as `ANN@example.com` answers 201.

Missing: without the trim and lowercase, the body echoes the raw value and the second sign in answers 401.

### Taken email is refused in any letter case

Test: sign up `bo@example.com`, then a second sign up per row:
- `bo@example.com`
- `BO@EXAMPLE.COM`
- ` Bo@Example.com `

It observes 409 `email_taken` for each row, and one `accounts` row with that email.

Missing: without the unique check on the normalized email, the case variants answer 201 and add rows.

### Invalid fields are refused one entry per field

Test: `POST /v1/accounts` with these rows:
- no `@` gives one entry, `email`, `email must contain exactly one @`
- two `@` gives the same entry
- nothing before `@` gives `email must have text before the @`
- nothing after `@` gives `email must have text after the @`
- 255 characters gives `email must be at most 254 characters`
- an 11 character password gives one entry, `password`, `password must be 12 to 128 characters`
- a 129 character password gives the same entry
- a bad email and a bad password together give two entries, one per field

It observes 400 `request_invalid` with detail `The request has invalid fields.`, exactly those `errors` entries, and no new row.

Missing: without field validation, the row answers 201. Without collecting both fields, the last row shows one entry.

### Unreadable bodies are refused

Test: `POST /v1/accounts` with these rows:
- the body `not json` with the JSON content type gives `The request body is not valid JSON.`
- `{"email":"a@example.com"}` gives `The request body lacks a field or has a field of the wrong type.`
- `{"email":"a@example.com","password":123456789012}` gives the same detail
- a valid body with `content-type: text/plain` gives `The request content type must be application/json.`

It observes 400 `request_invalid` with that detail, `errors` `[]`, and a body that never contains the submitted values.

Missing: without `rejected_body`, axum's plain text rejection answers 400 or 415 with no problem body. The text echoed in it fails the last assertion.

### Two sign ups at once with one email

Test: twenty rounds. Each round sends two sign ups for a fresh email at the same moment, on concurrent connections. It observes, every round, exactly one 201 and one 409 `email_taken`, and one `accounts` row for that email.

Missing: if the unique violation were not mapped, the loser answers 500. If there were no unique constraint, both answer 201 and two rows exist.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(accounts): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

These facts come from the code as built:
- `src/services/accounts/email.rs` and `password.rs` hold the messages above.
- `src/server/rest/json_body.rs` holds the rejection details.
- `src/repositories/accounts/mod.rs` maps a unique violation to `EmailTaken`.

The race test needs two requests in flight at once. Extend the harness for that (threads or tokio tasks), so later tasks reuse it.

### Change map

- **Responsibility.** `tests/accounts/` holds these tests. `tests/harness/` grows only where tests need it.
- **Seam.** The `ticket-desk` binary over HTTP, and its database file for reading rows.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test accounts` output, the server test result, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
