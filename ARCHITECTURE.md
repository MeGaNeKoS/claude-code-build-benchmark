# Architecture

Ticket Desk: a support ticket HTTP API over one SQLite file, one instance behind a TLS proxy. Execution starts in `src/main.rs`, which calls `app`; `app` builds every part once, then runs the REST server and the ticket closing job until shutdown.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| main | `src/main.rs` | process entry; calls `app` and turns its result into the exit code |
| app | `src/app.rs` | composition root: config to domain values, construction, startup order, shutdown |
| rest | `src/server/rest/` | routes, bearer extraction, request and response shapes, product error to problem+json mapping, the one problem formatter |
| scheduler | `src/server/scheduler/` | the 60 second tick that triggers ticket closing |
| accounts | `src/services/accounts/` | email and password rules, roles, sign up, sign in, sessions and tokens, sign in throttling rule, agent provisioning, account errors, store ports |
| tickets | `src/services/tickets/` | ticket and comment values, the lifecycle transition function, visibility, ticket use cases, ticket errors, store port |
| account store | `src/repositories/accounts/` | SQL and row mapping for accounts and sessions; the in-memory sign in failure record |
| ticket store | `src/repositories/tickets/` | SQL and row mapping for tickets and comments, conditional status updates |
| config | `src/infrastructure/config/` | reading and parsing environment variables into raw typed settings |
| database | `src/infrastructure/database/` | SQLite pool, pragmas, embedded migrations |
| telemetry | `src/infrastructure/telemetry/` | JSON log subscriber setup |
| clock | `src/pkg/clock/` | `Clock` trait and the system clock |
| password | `src/pkg/password/` | Argon2id hash and verify, bounded concurrency, off the async threads |
| migrations | `migrations/` | reversible SQL migrations, embedded at build |

## Dependencies

main -> app
app -> rest, scheduler, accounts, tickets, account store, ticket store, config, database, telemetry, clock, password
rest -> accounts, tickets, clock
scheduler -> tickets
tickets -> accounts, clock
accounts -> clock, password
account store -> accounts, database
ticket store -> tickets, accounts, database
config -> (none)
database -> (none)
telemetry -> (none)
clock -> (none)
password -> (none)

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP request | JSON body, path, query, `Authorization` header | `accounts` and `tickets` domain values | rest |
| HTTP response | domain values, product errors | JSON, `application/problem+json` | rest |
| Environment | raw variables | typed settings | config |
| Settings to domain | agent email and password strings | `accounts::Email`, `accounts::Password` | app |
| Database row | stored row | `accounts` and `tickets` domain values | account store, ticket store |
| Bearer token | opaque token | SHA-256 digest for lookup | accounts |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| Async runtime | `tokio` | app, rest, scheduler, password |
| HTTP routing and extraction | `axum` | rest |
| HTTP middleware: timeout, body limit, request id, tracing | `tower`, `tower-http` | rest |
| Connection serving with header read timeout | `hyper`, `hyper-util` | app |
| SQL and migrations | `sqlx` (sqlite, runtime-tokio, migrate) | database, account store, ticket store |
| Serialization | `serde`, `serde_json` | rest, config |
| Error types | `thiserror` | all modules with errors |
| Logging | `tracing`, `tracing-subscriber` (json, env-filter) | all; setup in telemetry |
| IDs | `uuid` (v7, serde) | accounts, tickets, stores, rest |
| Time | `time` (RFC 3339, serde) | clock, accounts, tickets, stores, rest |
| Password hashing | `argon2` | password |
| Random bytes | `rand` (OS source) | accounts, password |
| Token digest | `sha2` | accounts |
| Token encoding | `base64` (url safe, no padding) | accounts |

## Defaults

- Toolchain: the installed `stable` toolchain (Rust 1.94.0), named by channel in `rust-toolchain.toml`, edition 2024, one binary crate `ticket-desk`.
- Config comes from environment variables: `TICKET_DESK_BIND` (default `127.0.0.1:8080`), `TICKET_DESK_DATABASE_PATH` (default `./ticket-desk.db`), `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD` (both required), `RUST_LOG` (default `info`).
- The proxy owns TLS, HSTS, and per-client rate limiting. The service sends no CORS headers.
- Routes sit under `/v1`: `POST /accounts`, `POST /sessions`, `POST /tickets`, `GET /tickets`, `GET /tickets/{id}`, `POST /tickets/{id}/comments`, `GET /tickets/{id}/comments`, `POST /tickets/{id}/take`, `POST /tickets/{id}/resolve`, `POST /tickets/{id}/reopen`.
- Errors follow RFC 9457 with `type` `urn:ticket-desk:problem:<kebab-code>` and a stable snake_case `code`. Refusals: `ticket_transition_refused`, `reopen_window_ended`, and `ticket_closed` are 409; `permission_required` is 403; `email_taken` is 409; `rate_limited` is 429; `service_busy` is 503.
- Email is trimmed and lowercased, at most 254 characters, with text on both sides of one `@`. There is no email verification, so sign up answers `email_taken` and reveals that an address has an account.
- Password is 12 to 128 characters. Hashing uses Argon2id with the `argon2` crate's default parameters. At most 4 hashes run at once; a caller waiting more than 8 seconds for its turn gets 503 `service_busy`, before the 10 second request timeout.
- Sign in: an unknown email runs a hash against a dummy so it takes as long as a wrong password. 5 failures for one email within 15 minutes lock that email for the rest of the 15 minutes. The failure record is in memory and resets on restart.
- Session token: 32 random bytes, base64url. Only its SHA-256 digest is stored. It lasts 24 hours with no refresh and no sign out. An account's expired sessions are deleted when it signs in.
- Agent: one account from config, created at startup when absent. Its password is set from config on every start. Startup fails when the email belongs to a customer. No request creates an agent.
- Lengths are counted in Unicode scalar values after trimming: title 1 to 200, description 1 to 10,000, comment 1 to 5,000.
- Lifecycle, owned by one function in `tickets`:
  - take: an agent moves `open` to `in_progress` and is set as assignee
  - resolve: an agent moves `in_progress` to `resolved` and `resolved_at` is set
  - reopen: the opener moves `resolved` to `open` while now is before `resolved_at` plus 7 days; assignee and `resolved_at` are cleared
  - close: the job moves `resolved` to `closed` once 7 days have passed; `closed_at` is `resolved_at` plus 7 days
- From the 7 day mark every write is refused, whether or not the status is stored as `closed` yet. The stored status follows within 60 seconds.
- Customers open, comment, and reopen. Agents take, resolve, and comment on any ticket. Agents do not open tickets. Comments are allowed on `open`, `in_progress`, and `resolved` tickets inside the window, and do not change status.
- A customer asking about another customer's ticket gets the same 404 as for one that does not exist.
- Lists: tickets newest first, comments oldest first. `limit` defaults to 50 with a maximum of 100. The cursor is opaque.
- Status writes are conditional updates on the status that was read, so a racing change gets 409.
- Tables: `accounts` (email unique), `sessions` (token digest key, account foreign key), `tickets` (status check constraint; indexes on opener and on status with `resolved_at`), `comments` (index on ticket). Migrations are reversible up and down pairs.
- IDs are UUID v7. Times are stored in UTC and sent as RFC 3339.
- SQLite runs with WAL, foreign keys on, and a 5 second busy timeout.
- Limits: request body 64 KiB, request 10 seconds, header read 10 seconds, shutdown 20 seconds after Ctrl+C or SIGTERM.
- `X-Request-Id` is the caller's value when it is 1 to 128 visible ASCII characters, otherwise a new UUID. Logs are JSON on stdout, one line per request. Passwords, tokens, and hashes are never logged.

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Rust --kinds-Rust=fPsgitCvM --exclude=target <module path>
```
