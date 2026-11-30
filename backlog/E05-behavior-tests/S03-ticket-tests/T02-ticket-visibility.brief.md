# Brief: E05/S03/T02 Ticket visibility tests

## Must

1. `tests/tickets/ticket_visibility_positive.rs` holds the tests under "Each caller lists what it may see, newest first", "Paging returns every ticket once", "The default and maximum page sizes", and "Opener and agent read a ticket".
2. `tests/tickets/ticket_visibility_negative.rs` holds the tests under "Bad paging input is refused", with one row per case, "A hidden ticket answers as a missing one", and "A non UUID id is refused".
3. Every test passes with `cargo test --test tickets`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### Each caller lists what it may see, newest first

Test: customer A opens 3 tickets and customer B opens 2, interleaved. It observes:
- A's `GET /v1/tickets` holds exactly A's 3 ids, in reverse order of opening.
- B's holds exactly B's 2.
- The agent's holds all 5, newest first.
- `next_cursor` is `null` in all three lists.

Missing:
- Without the opener scope, A sees B's tickets.
- With ascending order, the order assertion fails.

### Paging returns every ticket once

Test: one customer opens 7 tickets. `GET /v1/tickets?limit=3` is called, then each `next_cursor` is passed back with `limit=3` until it is `null`. It observes:
- The pages hold 3, 3, and 1 tickets.
- Joined, the pages equal the full newest first list with no id repeated or skipped.
- `next_cursor` is a string on the first two pages and `null` on the last.

It then does the same as the agent over the same tickets plus one ticket by another customer, and observes 8 ids, in the same way.

Missing:
- With the cursor compared using `<=`, the boundary ticket is repeated.
- Without fetching one extra row, the last full page gives a cursor to an empty page.

### The default and maximum page sizes

Test: one customer opens 101 tickets. It observes:
- `GET /v1/tickets` with no `limit` holds 50 tickets and a cursor.
- `limit=100` holds 100 and a cursor.
- That cursor with `limit=100` holds the last 1 and `null`.

Missing: a different default, or a cap below 100, changes the counts.

### Opener and agent read a ticket

Test: a customer opens a ticket. It observes that `GET /v1/tickets/{id}` by that customer and by the agent each answer 200, with the body the open returned.

Missing: without the agent rule in `may_see_ticket`, the agent gets 404.

### Bad paging input is refused

Test: a customer with 2 tickets sends `GET /v1/tickets` with these rows:
- `limit=0` gives `limit`, `limit must be a whole number from 1 to 100`
- `limit=101` gives the same
- `limit=abc` gives the same
- `cursor=bogus!` gives `cursor`, `cursor must be a cursor from a previous page`
- `cursor=AAAAAAAAAAAAAAAAAAAAAA` gives the same
- a cursor taken from the agent's listing that names another customer's ticket gives the same

It observes 400 `request_invalid` with exactly that one `errors` entry. The last three rows have equal bodies once `request_id` and `instance` are removed.

Missing:
- Without the range check, `limit=0` or `limit=101` answers 200.
- Without `require_issued_cursor`, the last two rows answer 200.

### A hidden ticket answers as a missing one

Test: customer B opens a ticket. Customer A sends `GET /v1/tickets/{B's id}`, then `GET /v1/tickets/{a fresh UUID v7}`. It observes that both answer 404 `not_found` with detail `No ticket with this id is visible to you.`, and equal bodies once `request_id` and `instance` are removed.

Missing: without the visibility check, the first answers 200.

### A non UUID id is refused

Test: a customer sends `GET /v1/tickets/not-a-uuid`. It observes 400 `request_invalid` with one entry, `id`, `id must be a ticket id`.

Missing: a lookup of the raw text answers 404, not 400.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`. Build query strings with an encoder, not by joining raw cursor text.

These facts come from the code as built:
- `src/services/tickets/page.rs` holds the default of 50, the maximum of 100, and the `limit` message.
- `src/server/rest/paging.rs` holds the cursor message.
- `src/server/rest/tickets.rs` holds the 404 detail and the `id` message.
- The list is ordered by UUID v7 id, descending.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests, using the shared caller steps in the harness.
- **Seam.** The `ticket-desk` binary over HTTP.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test tickets` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
