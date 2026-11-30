# Brief: E05/S02/T01 Open and view tests

## Must

1. The tests below, in `tests/tickets/open_and_view_positive.test.ts` and `tests/tickets/open_and_view_negative.test.ts`, through the harness, each passing under `npm test`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

- **Open.** Test: a customer `POST /tickets {"title":"  Printer  ","description":"  jammed  "}`. Observes `201` with exactly `id`, `title:"Printer"`, `description:"jammed"`, `status:"open"`, `ownerId` the customer's id, `assigneeId:null`, `createdAt` and `updatedAt` the stand-in clock's time, `resolvedAt:null`, `comments:[]`. Missing: untrimmed text, or no ticket on a later view.
- **Boundary lengths accepted.** Rows: title of exactly 200 characters; description of exactly 10,000. Each `201`. Missing: an off by one refusal.
- **View.** Test: the owner and the agent each `GET /tickets/:id` on a ticket with two comments added at different clock times. Observes `200`, the same ticket fields as at open, and `comments` oldest first. Missing: `404` for the agent, or comments out of order.
- **Agent cannot open.** Test: the agent's `POST /tickets`. Observes `403 customers_only`, and the agent's `GET /tickets` lists no new ticket. Missing: `201`.
- **Field rules.** Rows, each `400 request_invalid` with one `errors` entry per bad field, and no ticket created (the customer's list is unchanged): empty title; whitespace title; title of 201 characters; empty description; whitespace description; description of 10,001 characters; missing title; missing description; both missing (two entries); title not a string. Missing: `201`.
- **Not visible.** Rows: another customer's token on the ticket; a random UUID; `not-a-uuid`. Each `404 not_found`, detail "no ticket matches this id", and the bodies equal apart from `request_id`. Missing: `200` for the other customer.
- **Authentication on these routes.** Rows: no header on `POST /tickets` and on `GET /tickets/:id` (`401 authorization_required`, `WWW-Authenticate: Bearer`); an expired token (clock moved past its lifetime) on each (`401 authorization_invalid`). Missing: `201` or `200`.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /tickets`, `GET /tickets/:id`, and `POST /tickets/:id/comments` (to set up comments) on the program the harness builds.
- **Reuse.** The harness in `tests/`; the limits in `src/services/tickets/tickets.rules.ts`; the detail texts in `src/server/rest/tickets.routes.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(tickets): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
