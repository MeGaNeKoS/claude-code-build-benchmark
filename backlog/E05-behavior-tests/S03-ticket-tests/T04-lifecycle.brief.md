# Brief: E05/S03/T04 Lifecycle tests

## Must

1. `tests/tickets/lifecycle_positive.rs` holds the test under "A ticket walks every state change inside the window".
2. `tests/tickets/lifecycle_negative.rs` holds four tests: "A change from the wrong status is refused with the status named", "A change by the wrong role is refused", "A change on a hidden or missing ticket answers 404", and "A change with a non UUID id is refused". Each has one row per case.
3. Every test passes with `cargo test --test tickets`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### A ticket walks every state change inside the window

Test: a customer opens a ticket, and the agent and the opener drive it through these steps. Each step is a `POST /v1/tickets/{id}/<change>` with no body, answering 200 with the ticket, and a `GET` after it returns the same body.

1. **take** (agent): `in_progress`, `assigned_to` the agent's id, `resolved_at` `null`, `updated_at` later than before.
2. **resolve** (agent): `resolved`, `assigned_to` unchanged, `resolved_at` equal to `updated_at`, which is later than before.
3. **reopen** (opener): `open`, `assigned_to` `null`, `resolved_at` `null`, `updated_at` later.
4. **take** (agent): `in_progress`, assigned again.
5. **resolve** (agent): `resolved`, with a `resolved_at` later than the first one.

At every step `closed_at` stays `null`, and `id`, `opened_by`, `title`, `description`, and `created_at` never change.

Missing: a transition that kept the assignee on reopen, or did not set `resolved_at` on resolve, or a store that did not write a column, fails that step's assertion on the read.

### A change from the wrong status is refused with the status named

Test: rows of ticket state, change, and actor. Each answers 409 `ticket_transition_refused` with the exact `detail`:
- open, resolve, agent: `ticket is open; only an in_progress ticket can be resolved`
- open, reopen, opener: `ticket is open; only a resolved ticket can be reopened`
- in_progress, take, agent: `ticket is in_progress; only an open ticket can be taken`
- in_progress, reopen, opener: `ticket is in_progress; only a resolved ticket can be reopened`
- resolved, take, agent: `ticket is resolved; only an open ticket can be taken`
- resolved, resolve, agent: `ticket is resolved; only an in_progress ticket can be resolved`

For each row, the `GET` after the refusal returns the body from before it, unchanged.

Missing:
- Without the status checks, the change answers 200 and the read shows a new state.
- A refusal that still wrote would fail the read.

### A change by the wrong role is refused

Test: rows, each answering 403 `permission_required` with the exact `detail`:
- the opener takes their open ticket: `Only an agent can take a ticket.`
- the opener resolves their in_progress ticket: `Only an agent can resolve a ticket.`
- the agent reopens a resolved ticket: `Only the customer who opened a ticket can reopen it.`

The read afterwards is unchanged.

Missing: without the role check, each answers 200.

### A change on a hidden or missing ticket answers 404

Test: customer B's tickets, in the status each change needs. The rows are:
- customer A sends take, resolve, and reopen to B's ticket
- each change sent to a fresh UUID v7, by the matching role

Each answers 404 `not_found`, detail `No ticket with this id is visible to you.`, with equal bodies once `request_id` and `instance` are removed. B's tickets read back unchanged.

Missing: without the visibility check, A's take answers 403 rather than 404, and A's reopen of B's resolved ticket answers 200.

### A change with a non UUID id is refused

Test: `POST /v1/tickets/not-a-uuid/take`, `.../resolve`, and `.../reopen`, by the agent, the agent, and a customer. Each answers 400 `request_invalid` with one entry, `id`, `id must be a ticket id`.

Missing: a lookup of the raw text would answer 404.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state, so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`. Everything past the 7 day mark belongs to E05/S03/T05, and concurrent changes belong to E05/S03/T06.

These facts come from the code as built:
- `src/server/rest/ticket_changes.rs` holds the wordings and the 404 detail.
- `src/services/tickets/lifecycle.rs` checks role first, then the window, then status.
- `src/services/tickets/service.rs` `apply_change` hides other customers' tickets before any of those checks.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests, using the shared caller steps in the harness.
- **Seam.** The `ticket-desk` binary over HTTP.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test tickets` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
