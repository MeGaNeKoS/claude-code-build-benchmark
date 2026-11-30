# Brief: E05/S03/T05 Ticket window tests

## Must

1. `tests/tickets/ticket_window_positive.rs` holds four tests: "A ticket inside its 7 days accepts a comment and a reopen", "A start closes the tickets past their 7 days", "A second start leaves closed tickets as they were", and "A running process closes a ticket within 70 seconds". The last is marked slow, so the ordinary run skips it, and it passes when run alone with `--ignored`.
2. `tests/tickets/ticket_window_negative.rs` holds two tests: "A resolved ticket past its 7 days refuses every change", and "A closed ticket refuses every change". Each has one row per change.
3. Every test passes with `cargo test --test tickets`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Setup shared by these tests

A "resolved ticket dated D" means:
1. A customer opens a ticket through the API.
2. The opener posts one comment, and the agent takes and resolves it.
3. The test sets the ticket's `resolved_at` and `updated_at` to D, and `created_at` to one hour before D, in the `tickets` table through sqlx.

D is a whole second in UTC. It is written in the RFC 3339 form the service stores. Call the window end E, which is D plus 7 days. In the problem `detail`, E appears in the RFC 3339 form the ticket body uses for its times. Confirm that form from a run.

The process runs the close pass once at startup, then every 60 seconds. A row dated while the process runs is not closed until the next pass. A test that needs a resolved ticket past its 7 days must finish its requests on it well inside that 60 seconds. It must also confirm in its final read that the ticket is still `resolved`.

## Tests

### A ticket inside its 7 days accepts a comment and a reopen

Test: in a running process, there are two resolved tickets dated 6 days 23 hours ago.
- On the first, the opener posts a comment, and the agent posts one. Both answer 201. The ticket is still `resolved` with `resolved_at` D.
- On the second, the opener reopens it. That answers 200 `open`, with `assigned_to` and `resolved_at` `null`.

Missing: if the window were measured from `created_at` (an hour earlier) or were shorter than 7 days, these would be refused with 409. If the window check ran with the wrong sign, they would also be refused.

### A resolved ticket past its 7 days refuses every change

Test: in a running process, there is a resolved ticket dated 8 days ago. The rows are:
- the opener comments: 409 `ticket_closed`, `this ticket closed at E; nothing on it changes`
- the agent comments: the same
- the agent takes: the same
- the agent resolves: the same
- the opener reopens: 409 `reopen_window_ended`, `the reopen window ended at E`

After the rows, `GET /v1/tickets/{id}` returns the body read before the rows: still `resolved`, with `resolved_at` D, `closed_at` `null`, and `updated_at` D. The comment list holds only the one comment from setup.

Missing: without `write_state` in the comment path, the comments answer 201. Without `refuse_if_closed` in take or resolve, those answer `ticket_transition_refused` and not `ticket_closed`. Without the window check in reopen, reopen answers 200.

### A start closes the tickets past their 7 days

Test: process 1 creates these tickets:
- X, a resolved ticket dated 8 days ago
- Y, a resolved ticket dated 6 days ago
- Z, an `open` ticket
- W, an `in_progress` ticket

Then process 1 stops, and process 2 starts on the same database. Before reading, the test waits for the startup close pass. It waits for the pass's log line on stdout, or for a read showing X `closed`, under a limit that fails the test, and never for a fixed time. Confirm from a run which event the process gives. It observes:
- X is `closed`, with `closed_at` equal to E and `resolved_at` still D.
- Y is still `resolved` with `closed_at` `null`.
- Z and W are unchanged.
- X appears, as `closed`, in the opener's `GET /v1/tickets` and in the agent's.
- Both the opener and the agent can read X and its comments with 200.

Then, on X, the same rows as "A closed ticket refuses every change" answer as stated there.

Missing: without the startup pass, X stays `resolved`. With `closed_at` taken from the clock, it differs from E. With the wrong cut off, Y closes too.

### A closed ticket refuses every change

Test: there is a ticket closed by the startup pass, as above. The rows are:
- the opener comments: 409 `ticket_closed`, `this ticket closed at E; nothing on it changes`
- the agent comments: the same
- the agent takes: the same
- the agent resolves: the same
- the opener reopens: 409 `reopen_window_ended`, `the reopen window ended at E`

The ticket and its comment list read back unchanged after the rows.

This test may share its setup with "A start closes the tickets past their 7 days". That is a judgment for you to make. Its rows still go in the negative file.

Missing: without the `closed` status checks, take and resolve answer `ticket_transition_refused`, and comment answers 201.

### A second start leaves closed tickets as they were

Test: process 2 above closed X. The test records X's body. Then it dates a further ticket V, resolved, 9 days ago. Process 2 stops and process 3 starts on the same database. The test waits, as before, until V reads `closed`, which shows the startup pass ran. It observes that X's body equals the recorded one, `closed_at` and `updated_at` included.

Missing: a pass that rewrote already closed tickets would change X's `updated_at`.

### A running process closes a ticket within 70 seconds

Test: in a running process, a resolved ticket is dated 8 days ago after the process has finished its startup pass. The test waits, under a 70 second limit, for the ticket to read `closed`, with `closed_at` E, with no restart. Marked slow with a reason.

Missing: without the periodic tick, the ticket stays `resolved` past the limit.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state, so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`. Concurrent changes belong to E05/S03/T06.

These facts come from the code as built:
- `src/services/tickets/lifecycle.rs` sets `TICKET_WINDOW` to 7 days from `resolved_at`. `write_state` treats a `resolved` ticket at or past E as closed at E. Take and resolve check the role first, then the window, then the status. Reopen on a `closed` ticket answers `WindowEnded` with its `closed_at`.
- `src/server/rest/ticket_changes.rs` and `src/server/rest/comments.rs` build both details.
- `src/server/scheduler/mod.rs` runs `close_expired_tickets` on a 60 second tokio interval, with the first tick at once. It logs `close pass closed tickets` at info when it closed any.
- `src/services/tickets/service.rs` `close_expired_tickets` lists `resolved` tickets with `resolved_at` before now minus 7 days.
- `src/repositories/tickets/mod.rs` stores times as RFC 3339 text.
- The database runs in WAL mode with a busy timeout.
- The `time` crate is a dependency the tests can use.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests. `tests/harness/database.rs` gains the step that dates a ticket's rows, in one place.
- **Seam.** The `ticket-desk` binary over HTTP, and its database file, for dating rows only.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Say which wait event you used for the startup pass. Give the full `cargo test --test tickets` output, the output of the slow test run alone, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
