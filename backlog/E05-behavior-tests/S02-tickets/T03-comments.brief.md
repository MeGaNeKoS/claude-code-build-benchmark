# Brief: E05/S02/T03 Comment tests

## Must

1. The tests below, in `tests/tickets/comments_positive.test.ts` and `tests/tickets/comments_negative.test.ts`, through the harness, each passing under `npm test`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

- **Owner and agent comment.** Test: the owner comments `"  first  "` at clock T1, the agent comments at T2. Observes `201 {id, ticketId, authorId, authorRole:"customer", body:"first", createdAt:T1}` and the agent's with `authorRole:"agent"`; `GET /tickets/:id` lists both oldest first and `updatedAt` is T2. Missing: untrimmed body, wrong role, or `updatedAt` unmoved.
- **Comments on each changeable state.** Rows: the ticket `open`, `in_progress`, and `resolved` before its 7 day mark. Each comment `201`, and the ticket's `status`, `assigneeId`, and `resolvedAt` unchanged. Missing: a refusal, or a state changed by commenting.
- **Boundary length accepted.** A body of exactly 5,000 characters: `201`. Missing: an off by one refusal.
- **Not visible.** Rows: another customer; a random UUID; `not-a-uuid`. Each `404 not_found`, the bodies equal apart from `request_id`, and the ticket's comments unchanged. Missing: `201`.
- **Field rules.** Rows: empty body; whitespace body; 5,001 characters; missing `body`; `body` not a string; body not an object. Each `400 request_invalid` with the `errors` entry, and no comment stored (`GET` shows the same comments). Missing: `201`.
- **No token.** `401 authorization_required` on `POST /tickets/:id/comments`, and no comment stored. Missing: `201`.

Closed tickets and comments at the 7 day mark are E05/S03/T03; not here.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /tickets/:id/comments` and `GET /tickets/:id` on the program the harness builds; take and resolve routes to set up states.
- **Reuse.** The harness in `tests/`; the limit in `tickets.rules.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
