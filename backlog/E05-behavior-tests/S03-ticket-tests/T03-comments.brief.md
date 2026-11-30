# Brief: E05/S03/T03 Comment tests

## Must

1. `tests/tickets/comments_positive.rs` holds three tests: "Opener and agent comment, and the ticket's status holds", with one row per status; "Comments list oldest first and page once each"; and "A comment body is trimmed and counted in characters".
2. `tests/tickets/comments_negative.rs` holds three tests: "Invalid comment bodies are refused", with one row per case; "A hidden ticket's comments answer as a missing ticket"; and "Bad comment paging is refused", with one row per case.
3. Every test passes with `cargo test --test tickets`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### Opener and agent comment, and the ticket's status holds

Test: rows for a ticket that is `open`, `in_progress` (taken by the agent), and `resolved` (taken, then resolved). For each row, the opener posts `POST /v1/tickets/{id}/comments` and then the agent posts one. It observes:
- Each answers 201, with keys exactly `id`, `ticket_id`, `author_id`, `author_role`, `body`, and `created_at`.
- `author_role` is `customer` for the opener and `agent` for the agent, and `author_id` matches each account.
- After each comment, `GET /v1/tickets/{id}` shows `updated_at` equal to that comment's `created_at`.
- Status, `assigned_to`, and `resolved_at` are as they were before.

Missing:
- Without the `updated_at` write in `insert_comment`, `updated_at` stays put.
- A comment that changed the status fails the status assertion.

### Comments list oldest first and page once each

Test: on one ticket, the opener and the agent alternate 5 comments. It observes:
- `GET /v1/tickets/{id}/comments` holds the 5 in posting order, with `next_cursor` `null`.
- `limit=2` paging gives 2, 2, and 1, which joined equal the full list with no repeat or skip.
- The agent and the opener see the same list.

Missing: descending order, or a cursor compared using `>=`, fails the order or repeat assertion.

### A comment body is trimmed and counted in characters

Test: post `"  hello  "`, and a body of exactly 5,000 characters including `é`. It observes 201, with `body` equal to `"hello"` for the first and the full 5,000 characters for the second.

Missing: without the trim, the spaces remain. A byte count refuses the second.

### Invalid comment bodies are refused

Test: the opener posts with these rows:
- `"   "` gives `body`, `comment must not be empty`
- 5,001 characters gives `body`, `comment must be at most 5000 characters`
- `{}` gives 400 with detail `The request body lacks a field or has a field of the wrong type.` and `errors` `[]`
- `not json` gives 400 with detail `The request body is not valid JSON.`

It observes 400 `request_invalid` as stated. Afterwards the comment list is empty and the ticket's `updated_at` is unchanged.

Missing: without validation, the row answers 201, and the list holds a comment.

### A hidden ticket's comments answer as a missing ticket

Test: customer B opens a ticket. Customer A posts a comment to it and reads its comments, and does both on a fresh UUID v7. It observes:
- All four answer 404 `not_found`, with detail `No ticket with this id is visible to you.` and equal bodies once `request_id` and `instance` are removed.
- B's ticket has no comments afterwards.

Missing: without the visibility check, A's post answers 201.

### Bad comment paging is refused

Test: ticket X has 3 comments and ticket Y has 3 comments, both opened by one customer. That customer reads X's comments with these rows:
- `limit=0` gives `limit`, `limit must be a whole number from 1 to 100`
- `cursor=AAAAAAAAAAAAAAAAAAAAAA` gives `cursor`, `cursor must be a cursor from a previous page`
- a cursor taken from Y's `limit=1` page gives the same
- `GET /v1/tickets/not-a-uuid/comments` gives `id`, `id must be a ticket id`

It observes 400 `request_invalid` with exactly that one entry.

Missing: without `has_comment`, the Y cursor row answers 200.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through, the 7 day rule, and the races ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(tickets): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`. Comments on closed tickets and tickets past their 7 days belong to E05/S03/T05, not here.

These facts come from the code as built:
- `src/services/tickets/comment.rs` holds the comment messages.
- `src/repositories/tickets/comments.rs` orders by id, ascending.
- `src/services/tickets/service.rs` `list_comments` checks `has_comment` for a cursor.

### Change map

- **Responsibility.** `tests/tickets/` holds these tests, using the shared caller steps in the harness.
- **Seam.** The `ticket-desk` binary over HTTP.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test tickets` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
