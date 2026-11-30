# Brief: E05/S01/T03 Sign in and session tests

## Must

1. The tests below, in `tests/accounts/sign_in_positive.test.ts` and `tests/accounts/sign_in_negative.test.ts`, through the harness, each passing under `npm test`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

- **Sign in.** Test: sign up, then `POST /auth/signin` with the email in another letter case and the password. Observes `200 {token, expiresAt}`, `expiresAt` 24 hours after the stand-in clock's time; `GET /tickets` with the token answers `200`. Missing: `401` on the case change; no token.
- **Token stored hashed.** Test: after a sign in, read `sessions`. Observes one row whose `token_hash` is the SHA-256 of the token (encoded as `accounts.session.ts` encodes it) and no column holding the token. Missing: the token stored as sent.
- **Token lifetime.** Test: sign in, move the clock to `expiresAt` minus one second: `GET /tickets` `200`; move it to `expiresAt`: `401 authorization_invalid`, detail "the bearer token is unknown or has expired". Missing: `200` after expiry.
- **Wrong password and unknown email.** Test: a wrong password for a registered email, and any password for an unknown email. Each `401 invalid_credentials` with `WWW-Authenticate: Bearer`, and the two bodies equal apart from `request_id`. Missing: a body that tells the two apart.
- **Field rules.** Rows, each `400 request_invalid` with its `errors` entries: missing email, missing password, both, wrong types, body not an object, and each other rule `parseSignInPassword` and `parseEmail` apply. Missing: a `401` instead.
- **Sign in limit.** Test: five wrong passwords for one email, then the right one: `429 too_many_attempts` with `Retry-After`; another registered email signs in `200` meanwhile; move the clock to the end of the 15 minute window as `accounts.attempts.ts` computes it: the right password answers `200`; one second before that end it still answers `429`. Missing: `200` on the sixth attempt.
- **Secrets never logged.** Test: run `node dist/main.js` on a fresh database with `LOG_LEVEL=trace`, sign up, sign in, use the token on `GET /tickets`, stop it, read everything it wrote. Observes neither the password nor the token. Missing: the body or the header logged.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. Response timing equality is not tested: it cannot give the same result on every run.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /auth/signin` and an authenticated `GET /tickets` on the program the harness builds; `node dist/main.js` for the log test.
- **Reuse.** The harness in `tests/`; `SESSION_LIFETIME_MILLISECONDS`, `hashSessionToken` behavior as written in `src/services/accounts/accounts.session.ts` (assert its result, computed in the test with `node:crypto`, never by importing it); the window in `accounts.attempts.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(accounts): ...`) staging files by name.

## Report

For each Must by number: the `npm test` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
