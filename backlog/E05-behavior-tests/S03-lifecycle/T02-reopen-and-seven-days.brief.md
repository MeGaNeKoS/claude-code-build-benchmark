# Brief: E05/S03/T02 Reopen and 7 day window tests

## Must

1. The tests below, in `tests/tickets/reopen_positive.test.ts` and `tests/tickets/reopen_negative.test.ts`, through the harness, each passing under `npm test`.
2. After every refused request that does not close the ticket, `GET /tickets/:id` shows the ticket exactly as before.
3. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

The window is 7 days, `REOPEN_WINDOW_MILLISECONDS` in `src/services/tickets/tickets.transitions.ts`; the test states 7 days itself, never importing it. R is the clock time of the resolve.

- **Reopen.** Test: resolve at R, owner reopens at R plus one hour. Observes `200` with `status:"open"`, `assigneeId:null`, `resolvedAt:null`, `updatedAt` the reopen time; `GET` the same; the agent's take then `200`. Missing: `409`, or old assignee kept.
- **Last second of the window.** Test: reopen at R plus 7 days minus one second. Observes `200` `open`. Missing: `409 reopen_window_passed`.
- **At the mark.** Test: reopen at exactly R plus 7 days. Observes `409 reopen_window_passed`, detail "the 7 day reopen window ended at <R plus 7 days as ISO 8601 UTC>"; `GET` shows `closed`, `assigneeId` and `resolvedAt` kept, `updatedAt` the time of that request. Missing: `200`, or `resolved` afterwards.
- **After the mark, then again.** Test: reopen at R plus 8 days: `409 reopen_window_passed` and `closed`; a second reopen: `409 ticket_closed`, detail "the ticket is closed and nothing on it changes", `updatedAt` unchanged by the second. Missing: a second close write or a different code.
- **Window restarts on a new resolve.** Test: resolve at R, reopen at R plus 6 days, take, resolve at R2 (R plus 6 days plus one hour), reopen at R2 plus 6 days. Observes `200`. Missing: `409` from measuring against the first resolve.
- **Not resolved.** Rows: `open`, `in_progress`. Each `409 ticket_not_resolved`, detail "the ticket is <status>; only a resolved ticket can be reopened". Missing: `200`.
- **Agent refused.** The agent reopens a resolved ticket: `403 customers_only`, detail "only the ticket's owner reopens it". Missing: `200`.
- **Order of checks.** Rows: another customer on a resolved ticket: `404 not_found`; the agent on an `open` ticket: `403 customers_only` (role before state); the agent on a resolved ticket past its mark: `403 customers_only`, and the ticket is still `resolved` afterwards (no close on a role refusal). Missing: another code, or a close.
- **Unknown ids and tokens.** Random UUID and `not-a-uuid`: `404 not_found`; no token: `401 authorization_required`.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. Housekeeping is not started in these tests, so only requests change a ticket.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /tickets/:id/reopen` and the routes that set up states, on the program the harness builds, with its stand-in clock.
- **Reuse.** The harness in `tests/`; the details in `tickets.routes.ts` and `problem.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." "The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
