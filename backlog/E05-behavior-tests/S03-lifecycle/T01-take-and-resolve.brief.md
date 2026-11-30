# Brief: E05/S03/T01 Take and resolve tests

## Must

1. The tests below, in `tests/tickets/take_and_resolve_positive.test.ts` and `tests/tickets/take_and_resolve_negative.test.ts`, through the harness, each passing under `npm test`.
2. After every refused request in these tests, `GET /tickets/:id` shows the ticket exactly as before the request (every field and the comments).
3. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

The second agent needed for `not_assignee`: no request creates an agent, so the test runs the program's own bootstrap a second time over the same database file, `buildApp` with a config whose `agentEmail` and `agentPassword` differ, then `bootstrapAgent`, then closes that second build; the first service then signs that agent in over HTTP.

- **Full walk.** Test: open (T0), take (T1), resolve (T2), owner reopen (T3), take (T4), resolve (T5), the clock moved between steps. Observes at each step, in the response and in `GET /tickets/:id`: `open` with `assigneeId:null`, `resolvedAt:null`; `in_progress` with the agent as assignee, `resolvedAt:null`, `updatedAt:T1`; `resolved` with the same assignee, `resolvedAt:T2`, `updatedAt:T2`; `open` with both null, `updatedAt:T3`; then the same pattern at T4 and T5. The agent's list shows the same status at each step. Missing: any field left from an earlier state.
- **Take refused by state.** Rows: the ticket `in_progress`, `resolved`. Each `409 ticket_not_open`, detail "the ticket is <status>; only an open ticket can be taken". (`closed` is E05/S03/T03.) Missing: `200`.
- **Resolve refused by state.** Rows: `open`, `resolved`. Each `409 ticket_not_in_progress`, detail "the ticket is <status>; only an in_progress ticket can be resolved". Missing: `200`.
- **Customer refused.** Rows: the owner takes their open ticket; the owner resolves their in_progress ticket. `403 agents_only`, details "only agents take tickets" and "only agents resolve tickets". Missing: `200`.
- **Not the assignee.** Test: agent A takes; agent B resolves. Observes `403 not_assignee`, detail "only the assigned agent resolves it"; then A resolves `200`. Missing: B's `200`.
- **Order of checks.** Rows: another customer's take and resolve on any ticket: `404 not_found` (visibility first); the owner's take on an `in_progress` ticket: `403 agents_only` (role before state); agent B's resolve on an `open` ticket: `409 ticket_not_in_progress` (state before assignee). Missing: a different code in any row.
- **Unknown ids and tokens.** Rows: random UUID and `not-a-uuid` on take and resolve: `404 not_found`; no token: `401 authorization_required`. Missing: another answer.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /tickets/:id/take`, `/resolve`, `/reopen`, `GET /tickets/:id`, `GET /tickets` on the program the harness builds; `buildApp` and `bootstrapAgent` for the second agent.
- **Reuse.** The harness in `tests/`; the details in `src/server/rest/tickets.routes.ts` and `problem.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." "every rule, every refusal with its reason, every state a ticket moves through". From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
