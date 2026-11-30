# Brief: E05/S03/T04 Concurrent request tests

## Must

1. The tests below, in `tests/tickets/concurrency_positive.test.ts` and `tests/accounts/concurrency_positive.test.ts` (each concurrent case ends in an outcome both orders allow; there is no negative file unless a case needs one), through the harness, each passing under `npm test`.
2. Each test sends its requests together (started before any is awaited) and repeats the whole case at least 20 times on fresh tickets inside the test, with the same assertions every repetition.
3. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

- **Two takes.** Test: two agents (the second made as in E05/S03/T01) take one open ticket together. Observes exactly one `200` and one `409 ticket_not_open` naming `in_progress`; `GET` shows `in_progress` with the winner as assignee. Missing: two `200`s, or an assignee that is not the winner.
- **Same agent twice.** Test: the agent takes one open ticket with two requests together. Observes one `200` and one `409 ticket_not_open`. Missing: two `200`s.
- **Resolve and reopen together** on an `in_progress` ticket (assignee resolves, owner reopens). Observes one of the two orders: resolve `200` then reopen `200` and final `open`; or reopen `409 ticket_not_resolved` naming `in_progress`, resolve `200`, final `resolved`. Missing: a final state no order gives.
- **Reopen and take together** on a `resolved` ticket. Observes: reopen `200`, take `200`, final `in_progress`; or take `409 ticket_not_open` naming `resolved`, reopen `200`, final `open`. Missing: another combination.
- **Comments with a state change.** Test: three owner comments and the assignee's resolve together on an `in_progress` ticket. Observes every request `2xx`, all three comments stored once, final `resolved`, and `updatedAt` equal to the latest of the comment times and the resolve time. Missing: a lost comment, or a state other than `resolved`.
- **Comments and take at the 7 day mark.** Test: clock at the mark of a resolved ticket; an owner comment, an agent take, and an agent resolve together. Observes each `409 ticket_closed`, no comment stored, final `closed`. Missing: any `2xx`.
- **Housekeeping during requests.** Test: clock at the mark; start housekeeping while an owner comment on the expired ticket is in flight. Observes the comment `409 ticket_closed`, no comment stored, final `closed` with one close. Missing: a comment stored.
- **Sign ups for one email.** Test: five sign ups for one email together. Observes exactly one `201`, four `409 email_taken`, one `users` row. Missing: two accounts or a `500`.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. The service runs in one process with a synchronous SQLite driver; the tests assert the outcome a caller sees, whichever order the requests land in.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** The ticket and sign up routes on the program the harness builds; its `startHousekeeping`.
- **Reuse.** The harness in `tests/`, including the second agent setup from E05/S03/T01.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." "every state a ticket moves through, the 7 day rule, and the races." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, which order each repetition landed in (a count per order), and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
