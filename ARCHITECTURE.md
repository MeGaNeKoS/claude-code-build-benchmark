# Architecture

Ticket desk: a support ticket backend, JSON over HTTP, one Node process over one SQLite file, behind a reverse proxy that terminates TLS. Execution starts in `src/main.ts`, which loads the configuration, calls `buildApp` in `src/app.ts` to wire every module once, applies migrations, creates the agent account, starts the housekeeping job and the HTTP server, and owns shutdown. Behavior tests live in `tests/` and run with `npm test`: each builds the program with `buildApp` over a fresh SQLite file migrated by `applyMigrations`, with a stand-in `Clock`, listens on a free port, and sends real HTTP; housekeeping runs through the `startHousekeeping` that `buildApp` returns, and start failures run `node dist/main.js`.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| main | `src/main.ts` | process start: config, migrations, agent bootstrap, listen, signals, shutdown |
| app | `src/app.ts` | `buildApp`: constructs every store, service, and transport once and hands them to each other |
| rest | `src/server/rest/` | HTTP routes, request decoding, bearer token extraction, response encoding, the one problem+json formatter and the product error to problem mapping |
| jobs | `src/server/jobs/` | the housekeeping schedule: closing expired resolved tickets and purging expired sessions, every 60 seconds |
| accounts | `src/services/accounts/` | users, roles, email and password rules, sign up, sign in, sessions, the sign in attempt limit, agent bootstrap |
| tickets | `src/services/tickets/` | tickets, comments, the ticket state type and the one transition function, who may do what to a ticket |
| accounts store | `src/repositories/accounts/` | SQL and row mapping for users and sessions |
| tickets store | `src/repositories/tickets/` | SQL and row mapping for tickets and comments |
| config | `src/infrastructure/config/` | reading and validating environment variables into one typed config |
| database | `src/infrastructure/database/` | opening the SQLite file, pragmas, applying the SQL migrations in `migrations/` |
| password | `src/infrastructure/password/` | scrypt hashing and verification with a bound on concurrent and waiting hashes |
| clock | `src/pkg/clock/` | the `Clock` type and the system clock |

`migrations/` at the project root holds the numbered SQL files; it holds no TypeScript.

`tests/` at the project root holds the behavior tests, one folder per part of the product (`service`, `accounts`, `tickets`), with a `<area>_positive` and a `<area>_negative` file per behavior area, and the code only tests use beside them. Tests reach the program through `app`, `database`, `config`, and `clock`, and read or seed the database directly only for a state no request shows; no `src/` file imports from `tests/`.

## Dependencies

main -> app, config, database
app -> rest, jobs, accounts, tickets, accounts store, tickets store, database, password, clock, config
rest -> accounts, tickets
jobs -> accounts, tickets
tickets -> accounts, clock
accounts -> clock
accounts store -> accounts, database
tickets store -> tickets, accounts, database

Services declare the store, hasher, and clock interfaces they need; `app` passes the implementations. No store imports another store, and `rest` and `jobs` never import a store.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP request | JSON body, path params, query, `Authorization` header | validated command types of accounts and tickets | rest |
| HTTP response | domain types and product errors | JSON bodies and `application/problem+json` | rest |
| Environment | `process.env` strings | typed `Config` | config |
| Database row | SQLite rows (integer millisecond times, text ids) | accounts and tickets domain types | accounts store, tickets store |
| Session token | random bytes shown once to the client | SHA-256 hash stored in `sessions` | accounts |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| HTTP server, routing, body limit, timeouts | `fastify` 5 | rest, main |
| Logging | `pino`, through Fastify's logger | rest, jobs, main |
| Request body, query, and config validation | `zod` | rest, config |
| SQLite | `better-sqlite3` 12.11.1, pinned: the last version on npm that ships a prebuilt binary for Node 22 on win32 x64; 13.x releases ship none | database, accounts store, tickets store |
| Password hashing | `node:crypto` scrypt | password |
| Concurrency bound on hashing | `p-limit` | password |
| Tokens and ids | `node:crypto` `randomBytes`, `createHash`, `randomUUID` | accounts, tickets |
| Type checking and build | `typescript`, strict, ESM, `tsc` to `dist/` | all |
| Lint | `eslint` with `typescript-eslint` | all |
| Test runner and assertions | `node:test` and `node:assert/strict`, built in; slow tests are skipped unless asked for | tests |

## Function Map

```bash
rg -n '^(export )?(default )?(declare )?(abstract )?(async )?(function|const|let|class|interface|type|enum) \w+' --glob '*.ts' --glob '!dist/**' <module path>
```

## Defaults

Decisions the request left open, as the service implements them.

**Runtime and repository**
- Node 22.17 as installed; `package.json` `engines` is `>=22.17`. npm. Scripts: `build` (tsc), `lint` (eslint), `start` (node dist/main.js).
- Git on `main`, every commit signed with the configured key, Conventional Commits, no remote. `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md` are listed in `.git/info/exclude`. `.gitignore` holds `node_modules/`, `dist/`, `data/`, `.env`.
- No Docker anywhere.

**Configuration** (environment variables, validated at start; a missing or invalid one stops the process with a message naming it)
- `AGENT_EMAIL`, `AGENT_PASSWORD`: required.
- `HOST` default `127.0.0.1`, `PORT` default `3000`.
- `DATABASE_PATH` default `./data/tickets.db`; the directory is created if absent.
- `TRUST_PROXY` default `127.0.0.1`: the proxy address whose `X-Forwarded-For` is trusted for the client address in logs.
- `LOG_LEVEL` default `info`.

**Accounts**
- Roles are `customer` and `agent`. Sign up creates a customer. The only agent is the one from config.
- Email is trimmed and lowercased, must be a valid address, at most 254 characters, and is unique.
- Password is 12 to 128 characters.
- Sign up with an email already registered answers `409 email_taken`. This tells a caller the address has an account; the service sends no mail, so there is no channel to tell the real owner instead.
- Sign in answers `401 invalid_credentials` for an unknown email and for a wrong password alike, and runs a hash for an unknown email too, so both take the same time.
- After 5 failed sign ins for one email within 15 minutes, counted the same whether or not the email is registered, sign in for that email answers `429 too_many_attempts` with `Retry-After` until the window passes. The counter is in memory: one instance, and a restart clears it. At most 10,000 emails are tracked; expired entries go first.
- Passwords are hashed with scrypt (N=2^15, r=8, p=1, 16 byte salt, 64 byte key). At most 4 hashes run at once and at most 100 wait; past that the request answers `503 overloaded` with `Retry-After: 1`.
- The token is opaque: 32 random bytes, base64url, sent as `Authorization: Bearer <token>`. Only its SHA-256 hash is stored. It lives 24 hours from sign in, with no refresh and no sign out. Housekeeping deletes expired sessions.
- At every start the agent account from config is created if absent; if present, its password is set to the configured one. If the email belongs to a customer, start fails with a message saying so.

**Tickets**
- Only customers open tickets. Title 1 to 200 characters, description 1 to 10,000, after trimming. A new ticket is `open`.
- A customer sees and acts on their own tickets only; another customer's ticket answers `404 not_found`, the same as a ticket that does not exist. Agents see every ticket.
- Comments: the ticket's owner and any agent may comment, while the ticket is not `closed`. Body 1 to 5,000 characters. A ticket's detail lists its comments oldest first.
- Lists are newest first, `limit` 1 to 100 (default 20), with an opaque `cursor` for the next page.
- Ids are UUIDs. Times in the API are ISO 8601 UTC; in the database, integer milliseconds.
- States and transitions, all through one transition function:
  - take: `open` -> `in_progress`, any agent, who becomes the assignee.
  - resolve: `in_progress` -> `resolved`, the assignee only; records the resolve time.
  - reopen: `resolved` -> `open`, the ticket's owner only, before 7 days (168 hours) have passed since the resolve time; it clears the assignee and the resolve time.
  - close: `resolved` -> `closed` once 7 days have passed, by the system only. `closed` is final.
- A write on a resolved ticket at or past its 7 day mark is refused and closes the ticket in the same write: reopen answers `409 reopen_window_passed`; comment, take, and resolve answer `409 ticket_closed`. Housekeeping closes the rest every 60 seconds, so a read can show `resolved` for up to 60 seconds past the mark.
- Two agents taking one ticket at once: one wins; the conditional update in the store decides, and the other gets `409 ticket_not_open`.

**HTTP**
- Routes: `POST /auth/signup`, `POST /auth/signin`, `POST /tickets`, `GET /tickets`, `GET /tickets/:id`, `POST /tickets/:id/comments`, `POST /tickets/:id/take`, `POST /tickets/:id/resolve`, `POST /tickets/:id/reopen`.
- Every error is RFC 9457 `application/problem+json` with `type` `urn:ticket-desk:problem:<kebab code>`, `title`, `status`, `detail` (the reason in plain words), `code`, `request_id`, and `errors` (field errors, `[]` when none). A `401` carries `WWW-Authenticate: Bearer`.
- Refusals: a change the state does not allow is `409` with its own code (`ticket_not_open`, `ticket_not_in_progress`, `ticket_not_resolved`, `reopen_window_passed`, `ticket_closed`); an action the caller's role or relation does not allow is `403` (`agents_only`, `customers_only`, `not_assignee`, `not_ticket_owner`); bad input is `400 request_invalid`; a body over the limit is `413 payload_too_large`; no or bad token is `401 authorization_required` or `authorization_invalid`.
- Body limit 64 KiB. Headers must arrive within 10 seconds and the whole request within 30. Keep alive 72 seconds.
- The deployment target is Linux. On this Windows machine a signal sent by another process ends Node without running its handler (measured on Node 22.17 with `process.kill`), so here the shutdown sequence is shown through a scratch entry that calls the same shutdown function the signal handler calls.
- On SIGTERM or SIGINT the server stops accepting, gives in-flight requests 10 seconds, stops housekeeping, closes the database, and exits 0. An uncaught exception or unhandled rejection is logged and the process exits 1, for the process manager to restart.
- Logs are JSON from pino; the `Authorization` header and every `password` field are redacted.

**Storage**
- SQLite in WAL mode, foreign keys on, busy timeout 5 seconds, one connection.
- Schema (times are integer milliseconds since the epoch, ids are UUID text):
  - `users`: `id` primary key; `email` not null unique; `password_hash` not null; `role` not null, check in (`customer`, `agent`); `created_at` not null.
  - `sessions`: `token_hash` primary key; `user_id` not null, references `users`; `created_at`, `expires_at` not null. Index on `expires_at`.
  - `tickets`: `id` primary key; `owner_id` not null, references `users`; `title`, `description` not null; `status` not null, check in (`open`, `in_progress`, `resolved`, `closed`); `assignee_id` references `users`, null unless the status is `in_progress`, `resolved`, or `closed`; `resolved_at` null unless the status is `resolved` or `closed`; `created_at`, `updated_at` not null. Check constraints enforce both null rules. Indexes on (`owner_id`, `created_at`, `id`), (`created_at`, `id`), and (`status`, `resolved_at`).
  - `comments`: `id` primary key; `ticket_id` not null, references `tickets`; `author_id` not null, references `users`; `author_role` not null, check in (`customer`, `agent`), copied from the author at write time; `body` not null; `created_at` not null. Index on (`ticket_id`, `created_at`).
- A closed ticket keeps its `assignee_id` and `resolved_at` as they were when it closed.
- Migrations are numbered SQL files applied in order at start, tracked by `PRAGMA user_version`, each inside a transaction. The initial schema is one way: reverting it drops every table, so recovery from it is a restore of the database file. Backups are outside this service.
