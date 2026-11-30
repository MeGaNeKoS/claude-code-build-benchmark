# Brief: E05/S03/T01 Open ticket tests

## Must

1. `tests/tickets/main.rs` declares the tickets test target, so `cargo test --test tickets` runs it. It includes `tests/harness/` the way the other targets do.
2. `tests/tickets/open_ticket_positive.rs` holds the test under "A customer opens a ticket", with one row per case.
3. `tests/tickets/open_ticket_negative.rs` holds two tests: "Invalid fields are refused one entry per field", with one row per case, and "The agent cannot open a ticket".
4. Every test passes with `cargo test --test tickets`, run in the foreground.
5. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
6. Nothing under `src/` changes, and no crate is added.

## Tests

### A customer opens a ticket

Test: a customer sends `POST /v1/tickets`, then `GET /v1/tickets/{id}`, with these rows:
- `"  Printer down  "` and `"  It is on fire  "`
- a title of exactly 200 characters, which includes non ASCII characters such as `é`, so the limit is counted in characters and not bytes
- a description of exactly 10,000 characters

It observes, on the 201 and on the read:
- The keys are exactly `id`, `title`, `description`, `status`, `opened_by`, `assigned_to`, `created_at`, `updated_at`, `resolved_at`, and `closed_at`.
- `title` and `description` are trimmed.
- `status` is `"open"`.
- `opened_by` is the customer's account id, read from the `accounts` row.
- `assigned_to`, `resolved_at`, and `closed_at` are `null`.
- `created_at` equals `updated_at` and parses as RFC 3339 UTC.
- The read returns the same body as the 201.

Missing:
- Without the trim, the first row keeps the spaces.
- A byte count refuses the second row.
- A wrong row mapping makes the read differ from the 201.

### Invalid fields are refused one entry per field

Test: a customer sends `POST /v1/tickets` with these rows:
- title `"   "` gives `title`, `title must not be empty`
- 201 characters gives `title must be at most 200 characters`
- description `""` gives `description`, `description must not be empty`
- 10,001 characters gives `description must be at most 10000 characters`
- a bad title and a bad description give two entries

It observes 400 `request_invalid` with exactly those `errors`, and that the customer's `GET /v1/tickets` still lists no tickets.

Missing: without validation, the row answers 201 and the list holds a ticket. Without collecting both, the last row shows one entry.

### The agent cannot open a ticket

Test: the agent sends `POST /v1/tickets` with a valid body. It observes 403 `permission_required`, detail `Agents do not open tickets.`, and that the agent's `GET /v1/tickets` lists nothing.

Missing: without the role check, the answer is 201 and the list holds a ticket.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state, so write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

Five later tasks build on `tests/tickets/`: visibility, comments, lifecycle, the 7 day window, and concurrent changes. Where they will all need a step, such as signing up a customer and getting a token, opening a ticket, or getting the agent's token, put it in one place in the harness, so no test file copies it.

These facts come from the code as built:
- `src/services/tickets/title.rs` and `description.rs` hold the messages above, with lengths counted in characters after trimming.
- `src/server/rest/problem.rs` `PERMISSION_REQUIRED` holds the agent detail.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests. `tests/harness/` gains the shared caller steps.
- **Seam.** The `ticket-desk` binary over HTTP, and its database file for reading rows.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test tickets` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
