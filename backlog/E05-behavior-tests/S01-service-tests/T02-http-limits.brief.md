# Brief: E05/S01/T02 HTTP limits tests

## Must

1. `tests/server/http_limits_positive.rs` holds the test under "A body of exactly 64 KiB is accepted".
2. `tests/server/http_limits_negative.rs` holds the test under "Unknown path, wrong method, and oversized body answer problem responses", with one row per case. It also holds the test under "An unfinished header block is cut after 10 seconds", marked `#[ignore]` with a reason that says it is slow by design.
3. Every test passes with `cargo test --test server`. The ignored test passes with `cargo test --test server -- --ignored`. Both run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### A body of exactly 64 KiB is accepted

Test:
- **Seam:** `POST /v1/accounts` on a fresh process.
- **Request:** `content-type: application/json` and a valid sign up body, padded with JSON whitespace to exactly 65,536 bytes.
- **Observes:** the status is 201.

Missing: a limit one byte lower, or a limit counted with `<` rather than `<=`, answers 413.

### Unknown path, wrong method, and oversized body answer problem responses

Test: one fresh process, with one request per row:
- `GET /v1/no-such-path` gives 404 `not_found`.
- `DELETE /v1/accounts` gives 405 `method_not_allowed`.
- `POST /v1/accounts`, JSON content type, with 65,537 bytes, gives 413 `payload_too_large`.

For each row it observes:
- The status and the `code`.
- `content-type` is `application/problem+json`.
- The body has exactly the keys `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors`.
- `status` equals the HTTP status, `errors` is `[]`, and `request_id` equals the `X-Request-Id` response header.

Missing:
- Without `render_error_responses`, the 404 and the 405 come back from axum with an empty body and no problem content type.
- Without the body limit, the 413 row reaches the JSON handler and answers 400, or 201 when the padded body parses.

### An unfinished header block is cut after 10 seconds

Test:
- **Seam:** a raw `tokio::net::TcpStream` to the process.
- **Request:** the stream sends `GET /v1/tickets HTTP/1.1\r\nHost: test\r\n` and never the final blank line.
- **Observes:**
  - The server closes the connection: a read returns 0 bytes or a reset.
  - The close comes no sooner than 9 seconds and no later than 20 seconds after the send. The upper bound is the test's limit.
  - A second connection, which sends a complete request afterwards, answers.

Missing: without `header_read_timeout`, the connection stays open, and the read hits the 20 second limit.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason ... so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(server): ...`).

Build on `tests/harness/` from E05/S01/T01. Extend it where these tests need something it lacks, such as a raw request with a chosen body, or a header sent in a chosen way. A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

These are facts from the code as built:
- `src/server/rest/mod.rs` sets `MAX_REQUEST_BODY_BYTES` to `64 * 1024` through `RequestBodyLimitLayer` and `DefaultBodyLimit`.
- `src/app.rs` sets `HEADER_READ_TIMEOUT` to 10 seconds on the hyper connection builder.
- `src/server/rest/problem.rs` `render_error_responses` formats every response with a status of 400 or above.

### Change map

- **Responsibility.** `tests/server/` holds these tests, and `tests/harness/` grows only where the tests need it.
- **Seam.** The `ticket-desk` binary over HTTP and TCP.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full output of `cargo test --test server` and of `cargo test --test server -- --ignored`, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
