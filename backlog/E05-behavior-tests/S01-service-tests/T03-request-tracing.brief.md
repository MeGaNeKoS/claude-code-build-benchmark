# Brief: E05/S01/T03 Request tracing tests

## Must

1. `tests/server/request_tracing_positive.rs` holds two tests: the one under "An acceptable caller request id comes back", with one row per value, and the one under "Each request writes one log line".
2. `tests/server/request_tracing_negative.rs` holds the test under "An unacceptable request id is replaced", with one row per case.
3. Every test passes with `cargo test --test server`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### An acceptable caller request id comes back

Test: one fresh process. For each value, it sends `POST /v1/accounts` with a new customer (201), and `GET /v1/no-such-path` (404), each carrying the `X-Request-Id` value. The rows are:
- `abc-123`
- a value that uses every visible ASCII character from `!` (0x21) to `~` (0x7E) at least once
- exactly 128 characters

It observes that the response header equals the value sent on both requests, and that the 404 body's `request_id` equals it too.

Missing: without `PropagateRequestIdLayer`, there's no header on the response. If `drop_unacceptable_request_id` dropped acceptable values, the header would hold a new UUID instead.

### An unacceptable request id is replaced

Test: same requests as above, with these rows:
- an empty value
- 129 characters
- a value holding a space (0x20)
- a value holding the byte 0x80
- two `X-Request-Id` headers, each acceptable on its own

It observes that the response header parses as a UUID and differs from every value sent, and that the 404 body's `request_id` equals the header.

Missing: without `drop_unacceptable_request_id`, `SetRequestIdLayer` keeps the caller's value, and the header echoes it back.

### Each request writes one log line

Test: one fresh process with its stdout captured, and three requests with distinct request ids:
- `GET /v1/tickets` without a token (401)
- `POST /v1/accounts` (201)
- `GET /v1/no-such-path` (404)

For each id, it waits under a limit (10 seconds) until stdout shows a line for it. It then observes:
- Exactly one stdout line per id has the message `request finished`.
- That line parses as JSON and carries the method, the path, the status (matching the response), `latency_ms` as a number, and the request id.

Missing: without `log_response` on the `TraceLayer`, no such line appears, and the wait fails on its limit.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(server): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

These are facts from the code as built:
- `src/server/rest/request_id.rs` accepts a single `X-Request-Id` of 1 to 128 bytes, all from 0x21 to 0x7E. Anything else is removed, and `SetRequestIdLayer` then sets a new UUID.
- `src/server/rest/mod.rs` `log_response` writes `request finished` with `status` and `latency_ms`, inside a span holding `method`, `path`, and `request_id`.

Where the JSON layout places the span fields is read from the line the process writes. If a value can't be sent through the harness's HTTP client, such as an empty header or the byte 0x80, send that row with a raw `TcpStream` request.

### Change map

- **Responsibility.** `tests/server/` holds these tests, and `tests/harness/` grows only where the tests need it, for stdout capture and raw requests.
- **Seam.** The `ticket-desk` binary over HTTP, and its stdout.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test server` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
