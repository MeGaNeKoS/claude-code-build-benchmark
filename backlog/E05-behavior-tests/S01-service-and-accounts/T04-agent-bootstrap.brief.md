# Brief: E05/S01/T04 Agent bootstrap tests

## Must

1. The tests below, in `tests/accounts/agent_bootstrap_positive.test.ts` and `tests/accounts/agent_bootstrap_negative.test.ts`, each passing under `npm test`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.
3. Starting and stopping `dist/main.js` is written once, in `tests/service/program.process.ts`: these tests use it, and `tests/accounts/sign_up_negative.test.ts` drops its own copy of those helpers (`freePort`, `waitUntil`, `exited`) and uses it too, its tests unchanged in what they assert.

## Tests

The start seam is `node dist/main.js` with `AGENT_EMAIL`, `AGENT_PASSWORD`, `DATABASE_PATH`, `PORT` set, as an operator starts it; a second start over the same database file follows the first one's stop.

- **Agent from config.** Test: start on a fresh database; `POST /auth/signin` with the configured credentials. Observes `200` with a token, and the token's `POST /tickets/:id/take` on a customer's open ticket answers `200` (it acts as an agent). The `users` table holds that email with role `agent`. Missing: `401` at sign in.
- **Restart keeps one agent.** Test: start, stop, start again with the same config. Observes one `agent` row and sign in `200`. Missing: two rows or a start failure.
- **Restart with a new password.** Test: second start with a different `AGENT_PASSWORD`. Observes the new password `200`, the old `401 invalid_credentials`. Missing: the old one still works.
- **Sign up never makes an agent.** Test: sign up with a new email. Observes `role:"customer"`, and that token's take answers `403 agents_only`. Missing: an agent role.
- **Email belongs to a customer.** Test: start, sign up a customer, stop, start with `AGENT_EMAIL` set to that customer's email. Observes a nonzero exit, a message on stderr saying the email belongs to a customer account, nothing listening on the port, and the customer row unchanged. Missing: exit 0 and the customer turned agent.
- **Agent fields break the account rules.** Rows: `AGENT_PASSWORD` of 11 characters; an invalid `AGENT_EMAIL`; each missing. Each a nonzero exit with stderr naming the variable, and nothing listening. Missing: a start.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. Each spawned process is stopped on every exit of its test; a test waits for the process to listen or exit, under a limit that fails the test, never for a fixed time.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms). On Windows a signal from another process ends Node without running its handler; stopping a spawned service this way is fine for these tests, which assert nothing about shutdown.

- **Seam.** `node dist/main.js` and HTTP to it.
- **Reuse.** The harness in `tests/`, extended to start `dist/main.js` if it does not already; the messages in `agentRefusalMessage` in `src/app.ts` and `src/infrastructure/config/config.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(accounts): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
