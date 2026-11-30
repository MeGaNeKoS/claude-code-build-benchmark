# Brief: E05/S02/T03 Authentication tests

## Must

1. `tests/accounts/authentication_positive.rs` holds the test under "A signed in token is accepted", with one row per case.
2. `tests/accounts/authentication_negative.rs` holds two tests: "A missing header asks for a token" and "A bad token is refused", the second with one row per case.
3. Every test passes with `cargo test --test accounts`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### A signed in token is accepted

Test: `GET /v1/tickets` with these rows:
- a customer's token as `Bearer <token>`
- the agent's token as `Bearer <token>`
- a customer's token as `bearer <token>`, with the scheme in lower case

It observes 200 with an `items` array for each row.

Missing: if the token were not looked up, or the scheme compared case sensitively for the last row, the answer is 401.

### A missing header asks for a token

Test: `GET /v1/tickets` and `POST /v1/tickets` with no `Authorization` header. It observes:
- 401 `authorization_required`, with detail `Send the session token in an Authorization header as a Bearer token.`
- `WWW-Authenticate: Bearer`
- For the POST, no ticket row was added.

Missing: without the extractor on the route, the GET answers 200 and the POST answers 201 or 400.

### A bad token is refused

Test: `GET /v1/tickets` with these rows:
- `Authorization: Basic abc`
- `Bearer` with no token
- `Bearer not-a-token`
- `Bearer` followed by 43 base64url characters never issued
- the token of a real session whose `expires_at` was dated one minute in the past in the database

It observes 401 `authorization_invalid` with detail `The session token is malformed, unknown, or expired.` and `WWW-Authenticate: Bearer` for each row.

Missing:
- Without the expiry check, the expired row answers 200.
- Without the scheme check, the `Basic` row goes on to token parsing. It still answers 401 there, so that row guards only the code and detail.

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
- `src/server/rest/authentication.rs`: a missing header gives `AUTHORIZATION_REQUIRED`. A scheme other than `Bearer` (compared case insensitively), or a token that fails `SessionToken::parse`, gives `AUTHORIZATION_INVALID`. So does `authenticate` for an unknown or expired session.
- `problem_response` sets `WWW-Authenticate: Bearer` on every 401.

### Change map

- **Responsibility.** `tests/accounts/` holds these tests.
- **Seam.** The `ticket-desk` binary over HTTP, and its database file for dating a session in the past.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test accounts` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
