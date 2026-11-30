# Brief: E05/S03/T03 Closed tickets and housekeeping tests

## Must

1. The tests below: closed ticket and expiry cases in `tests/tickets/closed_positive.test.ts` and `tests/tickets/closed_negative.test.ts`; housekeeping cases in `tests/service/housekeeping_positive.test.ts` and `tests/service/housekeeping_negative.test.ts`. The ones marked slow pass under `npm run test:slow`, the rest under `npm test`.
2. After every refused request on a `closed` ticket, `GET /tickets/:id` shows the ticket and its comments exactly as before.
3. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

A fast housekeeping run is the harness's `startHousekeeping()`, which runs once when started, then `stop()`. R is the resolve time; the mark is R plus 7 days.

- **Closes with no request.** Test: resolve at R, clock at the mark, start housekeeping. Observes, with no request on that ticket in between, `GET /tickets/:id` and the agent's `GET /tickets` show `closed`, `assigneeId` and `resolvedAt` kept, `updatedAt` the mark. Missing: `resolved`.
- **Not before the mark.** Test: clock at the mark minus one second, run housekeeping. Observes `resolved` unchanged, and the owner can still reopen. Missing: `closed`.
- **Second run changes nothing.** Test: after the first close, move the clock an hour, run again. Observes `updatedAt` still the mark. Missing: `updatedAt` moved.
- **Only resolved tickets close.** Test: tickets `open`, `in_progress`, and resolved at R, clock far past the mark, run. Observes only the resolved one `closed`, the others unchanged. Missing: another closed.
- **More than one batch.** Test: more expired resolved tickets than one batch holds (`CLOSE_BATCH_SIZE` in `src/services/tickets/`, stated in the test as its number), set up through requests, one run. Observes every one `closed`. Missing: some still `resolved`.
- **Sessions purged.** Test: sign in at S, clock past `S` plus the session lifetime, sign in a second time (a live session), run. Observes no `sessions` row for the first token, one for the second, the first token `401`, the second `200`. Missing: the expired row still there.
- **Closed ticket refuses every write.** Rows on a closed ticket: owner reopen; agent take; agent resolve; owner comment; agent comment. Each `409 ticket_closed`, detail "the ticket is closed and nothing on it changes", no comment stored. Missing: any `2xx`.
- **Role refusals come first on a closed ticket.** Rows: owner take and resolve: `403 agents_only`; agent reopen: `403 customers_only`. Missing: `409 ticket_closed`.
- **Reads still work.** `GET /tickets/:id` by owner and agent, and both lists: `200` with the closed ticket. Missing: a refusal.
- **Expired before housekeeping.** Rows, each on its own ticket resolved at R, clock at the mark, no housekeeping: owner comment; agent take; agent resolve. Each `409 ticket_closed`, no comment stored, and `GET` then shows `closed` with `updatedAt` the time of that request. Missing: `201` or `resolved` afterwards.
- **Runs at start and every 60 seconds (slow).** Test: seed a database file through a first `node dist/main.js` run (a ticket resolved, then its `resolved_at` set back more than 7 days in the file, a state no request reaches with the system clock), start `node dist/main.js` on it, and wait for it. Observes the ticket `closed` right after start; then set a second ticket's `resolved_at` back the same way and observe it `closed` within 60 seconds plus a margin, and the log lines of both runs. Missing: no run at start, or no second run.
- **A failed run is logged and the next still runs (slow).** Test: start `node dist/main.js` on a database whose `sessions` table the test has renamed, wait for the run at start, restore the table, wait for the next run. Observes an `error` log line for the failed run naming the failure, then a successful run line, and an expired ticket seeded before the second run `closed`. Missing: no error line, or no run after the failure.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. A test waits for a log line or a state under a limit that fails it, polling over HTTP at short intervals, never one fixed sleep.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** The ticket routes on the program the harness builds; `startHousekeeping` that `buildApp` returns; `node dist/main.js` and its log for the slow tests.
- **Reuse.** The harness in `tests/`; `src/server/jobs/housekeeping.ts` for the log messages and the interval; the details in `tickets.routes.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." "after 7 days it is closed and nothing on it changes." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, `npm test`, and `npm run test:slow` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` and `npm run test:slow` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
