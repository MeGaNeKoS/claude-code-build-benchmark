# Brief: E05/S01/T01 Test harness and requests the service refuses

## Must

1. `ARCHITECTURE.md` at the project root is replaced, whole, by the content of `backlog/ARCHITECTURE.draft.md` (the user approved the tests section it now holds). It stays uncommitted, as before.
2. `npm test` compiles what it needs, runs every test file under `tests/`, exits 0 when all pass and non zero when one fails. Slow tests are skipped by `npm test` and run by a second script, `npm run test:slow`, which runs only them. `npm run lint` covers `tests/` with the same rules as `src/`. `npm run build` still builds only `src/` into `dist/`.
3. A harness under `tests/` starts the program the way `src/main.ts` does, through `buildApp`, over a new SQLite file in a fresh temporary directory, migrated by `applyMigrations` from `migrations/`, with a stand-in `Clock` the test can set and move, and listening on a free port on `127.0.0.1`; `bootstrapAgent` runs before the first request. It returns the base URL, the clock, the agent's credentials, access to the database file for seeding and reading a state no request shows, the `startHousekeeping` that `buildApp` returned, and a stop that closes the server, the database, and any housekeeping, and removes the directory. Every test stops what it started on every exit, pass or fail. Tests pass alone and together, in any order.
4. The tests below, in `tests/service/requests_positive.test.ts` and `tests/service/requests_negative.test.ts` (positive cases in the first, refusals in the second).

## Tests

Each refusal asserts the status, the `code`, `content-type: application/problem+json`, and that the body has exactly the members `type`, `title`, `status`, `detail`, `code`, `request_id`, `errors`, with `type` the URN `problem.ts` builds for that code.

- **Unknown route.** Test: `GET /nope` on a fresh service. Observes `404 not_found`, detail "no route matches this request". Missing: without the not found handler Fastify answers its own JSON with no `code` and no problem content type.
- **Body is not JSON.** Test: `POST /auth/signup` with `content-type: application/json` and body `{`. Observes `400 request_invalid` with one field error naming the body. Missing: without the parse error mapping the answer is Fastify's own 400 body, not the problem shape.
- **Wrong content type.** Test: `POST /auth/signup` with `content-type: application/xml` and a body. Observes `415 unsupported_media_type`. Missing: Fastify's own 415 body. (`text/plain` is parsed by Fastify and answers `400 request_invalid` naming the body; keep that row as well.)
- **Body too large.** Test: `POST /auth/signup` with a JSON body over 65536 bytes. Observes `413 payload_too_large`. Missing: without the body limit the request reaches the route and gets a field error or a `201`.
- **No token.** Test: `GET /tickets` with no `Authorization`. Observes `401 authorization_required` and `WWW-Authenticate: Bearer`. Missing: without `requireActor` on the route the list answers `200`.
- **Malformed header.** Test: `GET /tickets` with `Authorization: Basic abc`. Observes `401 authorization_invalid`. Missing: same as above.
- **Unknown token.** Test: `GET /tickets` with `Authorization: Bearer` and a random token. Observes `401 authorization_invalid`, detail "the bearer token is unknown or has expired". Missing: `200`.
- **Positive, a signed in caller.** Test: sign up a customer, sign in, `GET /tickets` with the token. Observes `200` with an empty `items`. Missing: a `401` if the token did not authenticate; this also proves the harness serves the real program.

Before writing each test, follow it through the code as built and confirm what it observes now and with the behavior gone; correct any expected value above from the code (status, code, and detail text come from `src/server/rest/`), and report each correction.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write only the tests this brief names; change no file under `src/`. A test that fails because the built code is wrong has found a defect: stop and report it with its output before changing anything.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build, lint, and tests included, in the foreground and wait for it, with a long timeout (up to 600000 ms).

The architecture document now says: "Behavior tests live in `tests/` and run with `npm test`: each builds the program with `buildApp` over a fresh SQLite file migrated by `applyMigrations`, with a stand-in `Clock`, listens on a free port, and sends real HTTP; housekeeping runs through the `startHousekeeping` that `buildApp` returns, and start failures run `node dist/main.js`." and "Tests reach the program through `app`, `database`, `config`, and `clock`, and read or seed the database directly only for a state no request shows; no `src/` file imports from `tests/`." The test runner is `node:test` with `node:assert/strict`; no new dependency. Later tasks (sign up, sign in, bootstrap, tickets, lifecycle, races) reuse this harness, so give it what they need to set the clock and seed rows, and nothing tied to one test.

- **Seam.** HTTP to the program built by `buildApp` (`src/app.ts`), as `src/main.ts` builds it.
- **Reuse.** `buildApp`, `AppDependencies`, `App` in `src/app.ts`; `openDatabase`, `applyMigrations` in `src/infrastructure/database/database.ts`; `Config` in `src/infrastructure/config/config.ts`; `Clock` in `src/pkg/clock/clock.ts`; `Housekeeping` in `src/server/jobs/housekeeping.ts`; `MIGRATIONS_DIRECTORY` as `src/main.ts` derives it.

From the user: "Test the service the way a caller uses it, through the HTTP API with the real database" and "write no unit tests of single functions." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case." "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build`, `npm run lint`, and `npm test` exit 0 in the foreground; one signed Conventional Commit (`test(service): ...`) staging files by name (not `ARCHITECTURE.md` or `backlog/`).

## Report

For each Must by number, the command you ran and what came back: the `npm test` output with each test name, and one run where you broke a test's expectation in the test file (not the code) to show `npm test` exits non zero, then restored it. For each test, what it observes and the corrections you made to this brief's expected values. Give the commit hash and `git log --show-signature -1` output.
