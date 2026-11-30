# Brief: E05/S01/T02 Sign up tests

## Must

1. The tests below, in `tests/accounts/sign_up_positive.test.ts` and `tests/accounts/sign_up_negative.test.ts`, through the harness from E05/S01/T01, each passing under `npm test` except the one marked slow, which passes under `npm run test:slow`.
2. Each test, followed through the code as built, observes something different with its behavior gone; correct any expected value below from `src/` and report the correction.

## Tests

Every refusal asserts status, `code`, problem content type, and each entry of `errors` by `field` and `code`.

- **Sign up.** Test: `POST /auth/signup {"email":" Ana@Example.com ","password":"<12 characters>"}`. Observes `201` with exactly `id`, `email:"ana@example.com"`, `role:"customer"`, `createdAt` (ISO, the stand-in clock's time), no password or hash member; then the same credentials sign in with `200`. Missing: without trimming and lower casing the email comes back as sent; without the insert, sign in answers `401`.
- **Password stored hashed.** Test: after a sign up, read the `users` row for that email from the database file. Observes a `password_hash` that is not the password and does not contain it, in the scrypt format `src/infrastructure/password/` writes. Missing: the plain password in the column.
- **Boundary lengths accepted.** Rows: password of exactly 12 and exactly 128 characters; email of exactly 254 characters. Each `201`. Missing: an off by one rule refuses one of them.
- **Email taken.** Rows: the same email again; in upper case; with surrounding spaces. Each `409 email_taken`, and one row for that email in `users`. Missing: a second `201` and a second row.
- **Field rules.** Rows, each `400 request_invalid` with one `errors` entry per bad field: missing email; missing password; both missing (two entries); email without `@` (and any other form the email rule refuses, from `accounts.rules.ts`); email of 255 characters; password of 11 and of 129 characters; email not a string; body `[]`; body `"text"`. Missing: a `201` or a single entry where two fields are bad.
- **Password never logged.** Test: run `node dist/main.js` on a fresh database with `LOG_LEVEL=trace`, sign up with a distinctive password, stop it, and read everything it wrote. Observes no line containing the password. Missing: the body logged with the password.
- **Overloaded (slow).** Test: send enough concurrent sign ups with distinct emails to exceed 4 running plus 100 waiting hashes with the real hasher. Observes at least one `503 overloaded` with `Retry-After: 1`, every other answer `201`, and a `users` row for each `201` and none for each `503`. Missing: every answer `201`.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything. Extend the harness only where these tests need it.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

- **Seam.** `POST /auth/signup` on the program the harness builds; `node dist/main.js` for the log test.
- **Reuse.** The harness in `tests/` from E05/S01/T01; the field rules in `src/services/accounts/accounts.rules.ts`; the problem codes in `src/server/rest/problem.ts`.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, `npm test`, and `npm run test:slow` exit 0 in the foreground; one signed Conventional Commit (`test(accounts): ...`) staging files by name.

## Report

For each Must by number: the `npm test` and `npm run test:slow` output with each test name, what each test observes, and each correction to this brief. Give the commit hash and `git log --show-signature -1` output.
