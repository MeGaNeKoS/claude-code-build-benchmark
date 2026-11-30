# Brief: E05/S02/T02 List tests

## Must

1. The tests below, in `tests/tickets/list_positive.test.ts` and `tests/tickets/list_negative.test.ts`, through the harness, each passing under `npm test`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

- **Own tickets only.** Test: customers A and B each open tickets at distinct clock times; A lists. Observes `200 {items, nextCursor}` holding only A's tickets, newest first, without `comments`. Missing: B's tickets present.
- **Agent sees all.** Test: the agent lists the same data. Observes every ticket of A and B, newest first. Missing: an empty or partial list.
- **Same created time.** Test: two tickets opened at the same clock time. Observes both listed once, in the order the keyset gives (by `createdAt`, then `id`, as `tickets.store.ts` orders them). Missing: one lost or repeated across a page edge with `limit=1`.
- **Paging.** Test: 5 tickets, `?limit=2`, following `nextCursor` until `null`. Observes pages of 2, 2, 1, every ticket exactly once in newest first order, and `nextCursor: null` on the last. Missing: a repeat, a gap, or a cursor on the last page.
- **Default and largest page.** Test: 101 tickets (seeded through `POST /tickets`). No `limit` gives 20 items and a cursor; `limit=100` gives 100 and a cursor; the next page 1 and `null`. Missing: a different default or cap.
- **Bad query.** Rows: `limit=0`, `limit=101`, `limit=abc`, `limit=-1`, `limit=1.5`, `cursor=not-a-cursor`, a cursor that decodes but is not one the service built (take the forms `tickets.cursor.ts` refuses). Each `400 request_invalid` with an `errors` entry for that field. Missing: `200`.
- **No token.** `GET /tickets` without a valid token: covered in E05/S01/T01; not repeated.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `GET /tickets` and `POST /tickets` on the program the harness builds.
- **Reuse.** The harness in `tests/`; the page limits in `tickets.rules.ts`; `src/server/rest/tickets.cursor.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
