# Brief: E05/S03/T06 Concurrent change tests

## Must

1. `tests/tickets/concurrent_changes_positive.rs` holds two tests: "Concurrent comments all land" and "A reopen racing a take leaves a consistent ticket".
2. `tests/tickets/concurrent_changes_negative.rs` holds the test "Two identical changes at once: one wins, one is refused", with one row per change: take, resolve, and reopen.
3. In one test run, each test, and each row of the negative test, repeats at least 20 times, each time on a fresh ticket, and gives the same result every time.
4. Every test passes with `cargo test --test tickets`, run in the foreground.
5. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
6. Nothing under `src/` changes, and no crate is added.

## Sending at once

"At once" means each request runs on its own thread, and the threads wait at one barrier before sending, so the requests reach the service together. Each request uses its own connection. One process serves all repetitions of a test.

## Tests

### Two identical changes at once: one wins, one is refused

Test: the rows are:
- take: two takes by the agent on an `open` ticket
- resolve: two resolves by the agent on an `in_progress` ticket
- reopen: two reopens by the opener on a `resolved` ticket inside its 7 days

For each repetition, it observes:
- Exactly one answers 200.
- The other answers 409 `ticket_transition_refused`. Its `detail` is either the wrong status detail for the winner's state (for example `ticket is in_progress; only an open ticket can be taken`), or `the ticket changed while this request ran; read it again`.
- `GET /v1/tickets/{id}` then returns the winner's 200 body, `updated_at` included.

Missing:
- Without the conditional `update_ticket_status`, both answer 200, and the read matches only the later one.
- A refusal that still wrote makes the read differ from the winner's body.

### A reopen racing a take leaves a consistent ticket

Test: on a `resolved` ticket inside its 7 days, the opener's reopen and the agent's take are sent at once. Each repetition observes one of two outcomes, and that the ticket is in no other state:
- The take answers 409 `ticket_transition_refused`. The read shows `open`, with `assigned_to` `null` and `resolved_at` `null`, and equals the reopen's 200 body.
- The take answers 200. The read shows `in_progress`, with `assigned_to` the agent's id and `resolved_at` `null`, and equals the take's 200 body.

The read never shows `in_progress` with `resolved_at` set, and never `open` with an assignee. The report states how many repetitions gave each outcome.

Missing: a take that kept `resolved_at`, or a reopen written over a take without the status condition, gives one of the forbidden states.

### Concurrent comments all land

Test: on one `open` ticket, the opener and the agent send 10 comments at once, 5 each, each with a distinct body. It observes:
- All 10 answer 201.
- `GET /v1/tickets/{id}/comments?limit=100` holds exactly those 10 ids and bodies, with none missing or repeated.

The test makes no assertion on the ticket's `updated_at`.

Missing: a lost write, or a store error under contention that answered 500 or 503, fails the count or the 201 check.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state, so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect, including any repetition that breaks a stated outcome. Report it with its output, and do not change `src/`.

These facts come from the code as built:
- `src/services/tickets/service.rs` `apply_change` writes through `update_ticket_status(ticket, expected)`. That write succeeds only while the row still holds the status read. A lost race becomes `ChangeTicketError::Raced`.
- `src/server/rest/ticket_changes.rs` maps `Raced` to 409 `ticket_transition_refused` with `the ticket changed while this request ran; read it again`.
- The database runs in WAL mode with a busy timeout.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests. If a step to send requests at once is needed, it goes in the harness in one place.
- **Seam.** The `ticket-desk` binary over HTTP.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. For the identical change rows, give how many repetitions refused the loser with each `detail`. Give the full `cargo test --test tickets` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
