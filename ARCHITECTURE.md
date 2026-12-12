# Architecture

Ticket Desk is a single Rust process that serves a versioned JSON API behind a TLS reverse proxy and stores its data in local SQLite. Execution starts in `src/main.rs`. The composition root validates configuration, opens the database, applies migrations and reconciles the configured agent before binding the listener.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| entry | `src/main.rs`, `src/runtime.rs` | Startup wiring, request lifecycle and shutdown |
| rest | `src/server/rest/` | Routes, request and response types, bearer extraction, request limits and Problem Details |
| accounts | `src/services/accounts/` | Account credentials, roles, authentication, sessions and agent bootstrap |
| tickets | `src/services/tickets/` | Ticket access, comments, state transitions and the closure deadline |
| accounts store | `src/repositories/accounts/` | Account and session queries, transactions and row mapping |
| tickets store | `src/repositories/tickets/` | Ticket and comment queries, transactions and row mapping |
| config | `src/infrastructure/config/` | Environment and secret file decoding |
| sqlite | `src/infrastructure/sqlite/`, `migrations/` | Connection pool, database settings and embedded migrations |
| credentials | `src/infrastructure/credentials/` | Password hashing and verification, random bearer tokens and token digests |
| clock | `src/pkg/clock/` | Clock contract and UTC system clock |

## Dependencies

```text
entry -> rest, accounts, tickets, accounts store, tickets store, config, sqlite, credentials, clock
rest -> accounts, tickets
accounts -> clock
tickets -> accounts, clock
accounts store -> accounts, sqlite
tickets store -> tickets, accounts, sqlite
credentials -> accounts
```

The services own the repository and credentials ports they need. A ticket transaction belongs to the ticket store and exposes only ticket service types through its port. Ticket code accepts the authenticated account ID and role from accounts. No tickets operation writes account data. The composition root constructs the stores and runtimes once.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| Startup | Environment and agent secret file | Validated configuration and agent credentials | config for infrastructure settings, entry for account values |
| HTTP | Path, query, JSON and bearer header | Validated IDs, credentials, pagination and commands | rest |
| Authentication | Presented password or token | Password hash comparison or session lookup digest | credentials |
| SQLite | Rows and storage errors | Validated domain values and typed repository errors | accounts store, tickets store |
| HTTP response | Service results and errors | JSON and RFC 9457 Problem Details | rest |

### Accounts and sessions

Public signup always creates customer accounts. Emails are trimmed, case insensitive ASCII addresses, at most 254 bytes, with no display name or provider specific alias rewriting. Signup requires 15 to 128 Unicode characters in the password. Passwords are preserved verbatim, including spaces. The address is a login identifier. Email ownership verification, password recovery, customer password changes and account management are outside this service. Signup returns the same `204` for a valid address whether it is new or already registered, including the configured agent address. An existing account keeps its credentials. Duplicate signup follows the same password hashing path.

Passwords use Argon2id with a random salt, 19 MiB memory, two iterations and one lane as the baseline. Password operations run off the async executor with at most four active jobs and return `429` on saturation. Unknown addresses and wrong passwords return the same `401` after password verification work against a real or dummy hash. The REST layer limits validly shaped sign in and signup attempts to ten per normalized email per minute, across both routes. This process local limiter keeps at most 10,000 active keys, expires counts at the end of each window and returns `429` when it cannot admit a new key. The proxy rate limits both routes per source IP. [OWASP Password Storage](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html) and [OWASP Authentication](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html).

Sign in returns a 32 byte random opaque token encoded as unpadded base64url with an absolute 24 hour expiration. Only its SHA-256 digest is persisted. A successful sign in creates an independent session, removes expired sessions and retains at most ten sessions per account, evicting the oldest first. Revocation by sign out affects only the presented session. Tokens at their expiration instant, revoked tokens and malformed tokens are rejected. The current account role comes from storage.

The first startup creates exactly one agent from `TICKET_DESK_AGENT_EMAIL` and the UTF-8 password file named by `TICKET_DESK_AGENT_PASSWORD_FILE`. The file contains the exact password, with no implicit newline stripping. Startup with the same credentials preserves the account and sessions. Changing the configured password rotates the stored password and revokes its sessions in the same transaction. A changed agent email or collision with a customer fails startup without modifying credentials. The agent ID survives restarts and rotations.

### Tickets and comments

Customers can create tickets and read, list and comment on their own tickets. Agents read, list and comment across all tickets. Agents cannot create tickets or reopen them. Comments are append only and allowed in `open`, `in_progress` and `resolved`. Closed tickets and their comments remain readable to the same callers. There is no edit, delete, reassignment or manual close operation.

| Action | Actor | Required state | Result |
| --- | --- | --- | --- |
| Create | Customer | New ticket | `open`, no assignee |
| Take | Agent | `open` | `in_progress`, assigned to that agent |
| Resolve | Assigned agent | `in_progress` | `resolved`, with the current UTC time and a deadline seven days later |
| Reopen | Ticket owner | `resolved` and strictly before the deadline | `open`, clearing the assignee and resolution |
| Close | Time | At or after the deadline | `closed`, with the deadline as `closed_at` |

Seven days means 604,800 seconds. The service derives effective state from the recorded resolution and the current UTC clock, including on reads and after downtime. It stores the resolution and derives closure without a background job. The host must keep UTC accurate and avoid backward clock steps while serving. For writes involving an existing ticket, acquire the SQLite write transaction before reading its state and sampling the clock. Use that sample for the decision and any stored timestamp. If a successful reopen is followed by another resolution, the new resolution starts a new window. A closed ticket never accepts a transition or comment.

Titles, descriptions and comments are plain text, trimmed, required and capped at 200, 10,000 and 4,000 Unicode characters respectively. All resource IDs are UUIDv4. The ticket JSON contains `id`, `owner_id`, `title`, `description`, `status`, `assignee_id`, `created_at`, `updated_at`, `resolved_at` and `closed_at`. Unset fields are null. The effective `updated_at` is the closure deadline for closed tickets. Comments do not advance the ticket timestamp. Comment JSON contains `id`, `ticket_id`, `author_id`, `body` and `created_at`. API timestamps are UTC RFC 3339.

### HTTP contract

Routes below are relative to `/api/v1` except the two health routes. Protected calls use `Authorization: Bearer <token>`. JSON objects reject unknown fields. Action endpoints and sign out accept no body.

| Method and path | Access | Request and successful result |
| --- | --- | --- |
| `POST /accounts` | Public | `email`, `password`, returns `204` |
| `POST /sessions` | Public | `email`, `password`, returns `200` with `token`, `token_type` set to `Bearer`, `expires_at` |
| `DELETE /sessions/current` | Authenticated | Revokes the current session, returns `204` |
| `POST /tickets` | Customer | `title`, `description`, returns `201` with the ticket and its `Location` |
| `GET /tickets` | Authenticated | Returns `200` with a ticket page |
| `GET /tickets/{id}` | Authorized for ticket | Returns `200` with the ticket |
| `POST /tickets/{id}/comments` | Authorized for ticket | `body`, returns `201` with the comment |
| `GET /tickets/{id}/comments` | Authorized for ticket | Returns `200` with a comment page |
| `POST /tickets/{id}/take` | Agent | Returns `200` with the updated ticket |
| `POST /tickets/{id}/resolve` | Assigned agent | Returns `200` with the updated ticket |
| `POST /tickets/{id}/reopen` | Ticket owner | Returns `200` with the updated ticket |
| `GET /health/live` | Proxy or operator | Returns `200` with `{"status":"ok"}` |
| `GET /health/ready` | Proxy or operator | Returns the same `200` after a bounded database probe, or `503` |

Pages return `items` and nullable `next_cursor`. The default limit is 25 and the accepted range is 1 to 100. Use the opaque `cursor` from the previous response. Order tickets by newest first and comments by oldest first, with an immutable internal sequence as the cursor key. Scope every query by caller or ticket before applying the cursor. There are no list filters. Private responses use `Cache-Control: no-store`. Browser cross origin requests are disabled.

Ticket creation and commenting require a UUIDv4 `Idempotency-Key` header. The key is unique per customer for ticket creation and per ticket and author for comments. A repeat with identical normalized data returns `200` with the existing resource and the ticket `Location` where applicable. Reusing a key with different data returns `409`. A comment repeat after closure is refused like any comment write. State actions reject repeats that no longer meet their preconditions. After an uncertain action response the client reads the ticket before trying again. Sign in requests create independent sessions and are never automatically retried by the server.

One formatter returns `application/problem+json` with `type` (`urn:ticket-desk:problem:<kebab-code>`), `title`, `status`, `detail`, `instance`, `code`, `request_id` and `errors`. Field errors contain `field`, `code` and `detail`, with an empty array when none apply. The server generates the request ID, uses `/problems/{request_id}` for `instance` and echoes the ID in `X-Request-Id`. All `401` responses carry `WWW-Authenticate: Bearer`.

| Status | Codes and meaning |
| --- | --- |
| `400` | `request_invalid` for invalid JSON, input, ID, cursor or required header |
| `401` | `invalid_credentials`, `authorization_required` or `authorization_invalid` |
| `403` | `permission_required` for a route outside the caller's role or an agent who does not own the assignment |
| `404` | `not_found` for an unknown resource or a ticket outside the customer's visibility |
| `405` | `method_not_allowed`, with the allowed methods in `Allow` |
| `409` | `ticket_not_open`, `ticket_not_in_progress`, `ticket_not_resolved`, `ticket_closed` or `idempotency_conflict` |
| `413`, `415` | `body_too_large`, `unsupported_media_type` |
| `429` | `rate_limited`, with `Retry-After` in seconds |
| `503` | `storage_unavailable` for pool or database unavailability, or `request_timeout` |
| `500` | `internal_error`, with a generic detail and the cause logged by request ID |

For protected routes, authenticate before access checks. Apply the role rule before looking up a ticket, hide tickets outside the customer's scope, then check closure, state and assignment in that order. A hidden ticket and a missing ticket have the same response.

### Storage and operation

The store uses an embedded, versioned migration. The initial migration is one way because dropping the schema deletes live data. Startup fails before listening if config, migrations or bootstrap fail. Each connection enables foreign keys and uses WAL, full synchronous writes and a two second busy timeout. The pool has at most four connections and a three second acquisition timeout. Use a bundled SQLite release with the WAL reset fix. A write uses one transaction when it reads state before updating or changes more than one row. A crash or failure before commit leaves no partial change. Busy or unavailable storage returns `503`, with no automatic write retry. [SQLite WAL](https://www.sqlite.org/wal.html) and [SQLite transactions](https://www.sqlite.org/lang_transaction.html).

| Table | Keys, constraints and access paths |
| --- | --- |
| `accounts` | Account ID primary key, canonical email unique, role check, partial unique index for the single agent |
| `sessions` | Digest primary key, account foreign key, issue and expiry timestamps, indexes by expiry and by account and issue order |
| `tickets` | Sequence primary key, public UUID unique, owner and assignee foreign keys, checks tying stored state to assignment and resolution, index by owner and sequence, unique owner and creation key |
| `comments` | Sequence primary key, public UUID unique, ticket and author foreign keys, index by ticket and sequence, unique ticket, author and comment key |

Planning size is 10,000 accounts, 100,000 tickets and 1 million comments. The database lives on a local persistent disk, with filesystem access restricted to the service user and backup operator. Back up using SQLite's online backup operation and verify restore to a separate file before using a backup. [SQLite Online Backup API](https://www.sqlite.org/backup.html).

`TICKET_DESK_DB_PATH` is required. `TICKET_DESK_BIND` defaults to `127.0.0.1:8080`. Run one process under a supervisor with a local or otherwise private proxy link. The proxy terminates TLS, sets HSTS on HTTPS, blocks public health routes, limits slow headers and bodies, applies connection and per IP request limits, and avoids retrying writes. Starting proxy thresholds are five seconds for headers, ten seconds for the body, 60 requests per minute per IP across the credential routes and 300 per minute per IP overall. The service limits request bodies to 64 KiB, uses a 10 second request deadline and catches handler panics at the HTTP boundary. Proxy failures may use proxy response formats. Process logs include startup state, method, route template, status, duration and request ID. Logs exclude credentials, emails, bodies, bearer headers and untrusted correlation IDs. On Ctrl+C or the platform stop signal, stop accepting requests, allow up to 15 seconds to drain and close the SQLite pool within that budget.

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| Async runtime, blocking work and signals | `tokio` | entry, rest, credentials |
| HTTP transport and routing | `axum` | entry, rest |
| HTTP and service middleware | `tower`, `tower-http` with distinct features | rest |
| JSON serialization | `serde`, `serde_json` | rest |
| SQLite and migrations | `sqlx` | sqlite and stores |
| UUID values and v4 generation | `uuid` | rest, accounts, tickets and stores |
| Validated ASCII email syntax | `email_address` | accounts |
| UTC timestamps | `time` | clock, accounts, tickets, rest and stores |
| Password hashing | `argon2` | credentials |
| Operating system randomness | `getrandom` | credentials |
| Bearer and cursor encoding | `base64` | credentials, rest |
| Token digests | `sha2` | credentials |
| Structured diagnostics | `tracing`, with `tracing-subscriber` for output | entry, rest and storage adapters |

The binary uses Rust edition 2024 and the installed Rust 1.94 toolchain. The manifest and lockfile select compatible stable dependencies and disable unused features.

## Function Map

```powershell
rg -n '^\s*(pub(\([^)]*\))?\s+)?(async\s+)?(fn|struct|enum|trait|type)\s+\w+' --glob '*.rs' <module-path>
```
