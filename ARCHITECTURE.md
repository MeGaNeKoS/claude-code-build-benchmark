# Architecture

Ticket Desk is a Python 3.11 JSON API backed by SQLite. `python -m ticket_desk` wires one Uvicorn worker, checks configuration, runs migrations, provisions the agent, and starts serving behind a TLS reverse proxy. This document describes the production design submitted for approval.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| Entry point | `ticket_desk/__main__.py` | Configuration and dependency wiring, startup, maintenance scheduling, and shutdown |
| REST | `ticket_desk/server/rest/` | Routes, JSON contracts, authenticated request context, client IP admission, request budgets, problem responses, and access logs |
| Identity | `ticket_desk/services/identity/` | Email and password policy, customer signup, sign in, session validation, agent provisioning, and expired session cleanup |
| Tickets | `ticket_desk/services/tickets/` | Ticket and comment rules, visibility, ownership, assignment, transitions, and expiry |
| Identity store | `ticket_desk/repositories/identity/` | Account and session queries, row mapping, transaction scopes, and readiness probe |
| Ticket store | `ticket_desk/repositories/tickets/` | Ticket and comment queries, row mapping, and transaction scopes |
| Credentials | `ticket_desk/infrastructure/credentials/` | Argon2id, token generation, and token digesting |
| SQLite | `ticket_desk/infrastructure/database/` | SQLite connection settings, migration runner, and transaction mechanics |
| Configuration | `ticket_desk/infrastructure/configuration/` | Environment parsing and startup validation |
| Migrations | `migrations/` | Versioned SQL and schema constraints |

## Dependencies

```text
Entry point -> REST, Identity, Tickets, Identity store, Ticket store, Credentials, SQLite, Configuration
REST -> Identity, Tickets
Tickets -> Identity
Identity store -> Identity, SQLite
Ticket store -> Tickets, Identity, SQLite
SQLite -> Migrations (reads SQL)
```

Services declare their transaction and credential needs. The entry point supplies concrete dependencies, a UTC clock, and UUID generation. Tickets imports the authenticated actor type from Identity. REST calls the owning service and handles no ticket rules.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP | Headers, cursors, query values, and UTF-8 JSON | Validated commands, actor context, domain values, and back to JSON | REST invokes domain constructors and maps output |
| HTTP failure | Typed service, protocol, or framework error | HTTP status and Problem Details | REST |
| Storage | SQL rows and bound parameters | UUIDs, enums, UTC instants, and typed records | Owning store |
| Startup | Environment values and packaged migration files | Validated settings and numbered migration transactions | Configuration and SQLite |
| Credentials | Raw password or opaque token | Argon2id hash or SHA-256 digest | Credentials |

**API contract.** All product routes are under `/api/v1`. Only signup and sign in are public. Health routes are available to the operator on the private listener. Protected requests use `Authorization: Bearer <token>`. JSON requests reject unknown fields, duplicate keys, wrong types, and missing required values. Private, auth, and problem responses carry `Cache-Control: no-store`. No browser CORS origins are enabled. The versioned API reference lists exact schemas, headers, codes, and examples.

| Method and path | Input and result |
| --- | --- |
| `POST /api/v1/auth/signup` | Email and password. Generic `202` with an empty body for every valid signup, including an already registered email. |
| `POST /api/v1/auth/signin` | Email and password. `200` with `access_token`, `token_type` of `Bearer`, and UTC `expires_at`. |
| `POST /api/v1/tickets` | Customer sends title and description plus an `Idempotency-Key` UUID. `201` with ticket and `Location`. |
| `GET /api/v1/tickets` | Customers get their own tickets. Agents get every ticket. `200` with paginated tickets. |
| `GET /api/v1/tickets/{ticket_id}` | Same visibility as the list. `200` with the ticket. |
| `GET /api/v1/tickets/{ticket_id}/comments` | Same visibility as the ticket. `200` with paginated comments. |
| `POST /api/v1/tickets/{ticket_id}/comments` | Owner or any agent sends `body` plus an `Idempotency-Key` UUID. `201` with comment. |
| `POST /api/v1/tickets/{ticket_id}/take` | Agent takes an open ticket. `200` with ticket. |
| `POST /api/v1/tickets/{ticket_id}/resolve` | Assigned agent resolves a ticket in progress. `200` with ticket. |
| `POST /api/v1/tickets/{ticket_id}/reopen` | Owner reopens a resolved ticket before the deadline. `200` with ticket. |
| `GET /health/live`, `GET /health/ready` | `200` after startup. Readiness returns `503` when the database is inaccessible or its schema is unusable. |

Tickets expose `id`, `owner_id`, `assignee_id`, `title`, `description`, `status`, `created_at`, `updated_at`, `resolved_at`, and `closed_at`. Unset assignment and lifecycle timestamps are JSON null. Comments expose `id`, `ticket_id`, `author_id`, `body`, and `created_at`. IDs are UUIDs and timestamps are RFC 3339 UTC with millisecond precision. Lists return `items` and nullable `next_cursor`, with a relative `Link` for the next page when present. Default limit 25, maximum 100. Tickets use newest first and comments oldest first, both with UUID tie breaks. The cursor encodes the last sort key, version, and collection scope, and every page reapplies authorization. Titles are 1 to 200 characters, descriptions and comments 1 to 5,000, after trimming surrounding whitespace. Content is plain text. Reject invalid Unicode scalars and NUL. Comments leave ticket metadata intact.

**Ticket rules.** The four stored states are `open`, `in_progress`, `resolved`, and `closed`. A customer creates an unassigned open ticket. Taking it assigns the agent. Resolving records the decision time and keeps the assignment. The reopening window is exactly 604,800 seconds from the latest resolution, using UTC. Before that instant the owner can reopen to unassigned `open`, clearing the resolution date and preserving comments. At or after the cutoff the ticket is closed, including when the service was offline at the deadline. The closure time and last update time are the cutoff itself. The owner and agents can comment in the first three states. Closed tickets and their comments remain readable with their original visibility and are immutable. Automatic closure is the only path to `closed`. Title and description have no edit or delete endpoint.

The tickets domain owns one pure transition function for taking, resolving, reopening, and deadline closure. Reads apply deadline closure to their view using one clock sample per request. Writes acquire the SQLite writer lock before loading current state and sampling the clock for the decision. The maintenance loop uses the same transition function to store overdue closures. The due index finds candidates and writes use a fresh state under the lock. Clock and row values use UTC epoch milliseconds in SQLite. The host keeps UTC synchronized.

Ticket and comment creation deduplicate by caller and operation using the supplied UUID and normalized input. Same key and input return `200` for the existing resource, with the same ticket `Location` on a ticket replay. Same key with different input returns `409 idempotency_conflict`. A comment replay checks current read access and can return the original comment on a closed ticket. Keys live with their records. A transition replay or race that no longer meets the current state is refused. A client with an uncertain transition result can read the ticket. A successful sign in issues an independent session per call.

**Identity and access.** Public signup always creates customers. Email uses syntax validation without DNS checks, case insensitive canonicalization, and a 254 byte limit after normalization. Passwords are 15 to 128 Unicode characters, passed to hashing as entered, with a 512 byte UTF-8 limit. Argon2id uses 64 MiB, three passes, and one lane, with random salts. Valid signup attempts perform one hash, and sign in attempts verify one real or dummy hash before rejection. The public registration result is uniform by design. Sessions expire after 24 hours. Tokens carry 256 random bits and only their SHA-256 digests are stored. The current account role comes from SQLite on authenticated requests. Public email verification, customer password recovery, and customer session management are outside this API contract. [OWASP authentication guidance](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html), [OWASP password storage guidance](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html), [argon2-cffi API](https://argon2-cffi.readthedocs.io/en/stable/api.html).

The operator supplies `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD` at each start. A fresh database gets one agent in an atomic startup write. Restart with the same credentials preserves the account and sessions. A changed configured password rotates its hash and revokes agent sessions in the same transaction. A changed email on a provisioned database, or a collision with an existing customer, fails startup without promoting anyone. Configured secrets come from the process environment supplied by the operator's secret store.

**Errors.** One REST formatter emits RFC 9457 `application/problem+json` with `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and an `errors` array. The API generates a request UUID and returns it in `X-Request-ID`. Caller errors include `400 request_invalid`, `401 invalid_credentials`, `401 authorization_required`, `401 authorization_invalid`, `403 permission_required`, and `404 ticket_not_found` for both unknown and hidden tickets. An authenticated owner or agent sees a clear `409` for invalid state, including `ticket_already_taken`, `ticket_closed`, or `reopen_window_expired`. Resolving a ticket held by a different agent gives `403`. Requests can also receive `408` for a body deadline, `413` for size, `415` for media type, `429` for admission, and `503` for temporary storage failure. Framework errors such as `405` use the same formatter, retaining `Allow`. Every `401` carries `WWW-Authenticate: Bearer`. Unexpected faults yield a generic `500` and a server log with the cause. The proxy and HTTP server own refusals before the application receives a request. [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html).

**Schema and concurrency.** Plan for 10,000 accounts, 100,000 tickets, 1 million comments, and 100,000 active sessions on one local disk. These are sizing assumptions. Version 1 creates `accounts` (id, canonical email, role, password hash, creation time), `sessions` (token digest, account ID, expiry), `tickets` (the ticket fields plus creation key), and `comments` (the comment fields plus creation key). Primary keys cover direct reads. Unique indexes cover canonical email, the singleton agent role, ticket owner plus creation key, and comment author plus creation key. Foreign keys require valid owners, assignees, authors, and session accounts. Role, state, assignment, and timestamp checks constrain stored rows. Indexes cover account sessions and session expiry, ticket lists by creation time globally and by owner, the resolved deadline via the partial index on resolved time, and comments by ticket and creation time. The initial migration is one way to preserve user data. A backed up copy is the rollback path. Later versions preserve previous rows or migrate them in the same transaction as the schema version update.

SQLite uses rollback journaling, full synchronous commits, foreign keys, a one second busy timeout, parameter binding, and short-lived connections scoped to one operation or transaction. Writer operations use `BEGIN IMMEDIATE` and release resources on every exit. There is no automatic retry of a request write. On contention, clients get `503` with `Retry-After`. A failed transaction rolls back in full. The maintenance loop processes indexed batches of up to 100 due tickets and 100 expired sessions every 30 seconds. A bad ticket row is logged, skipped after three attempts in that process, and surfaced for operator repair. Storage outages end the current sweep and retry on the next tick. Restart resumes from durable timestamps. [SQLite transaction behavior](https://www.sqlite.org/lang_transaction.html), [SQLite rollback locking](https://www.sqlite.org/lockingv3.html).

**Operations.** `TICKET_DESK_DB_PATH` points to a durable local file. `TICKET_DESK_HOST` and `TICKET_DESK_PORT` default to `127.0.0.1` and `8000`. `TICKET_DESK_TRUSTED_PROXY_IP` enables forwarded client addresses from one explicit proxy IP. When absent, rate limits use the immediate peer address. The proxy strips inbound forwarding headers, supplies the client IP, and is the only caller allowed to reach the private listener in production. Enable HTTPS and HSTS at the proxy, and cap headers at 16 KiB, request bodies at 32 KiB, header receipt at five seconds, and total body receipt at ten seconds. REST also enforces the 32 KiB body limit on streamed input and its ten second deadline before decoding. Bound app admission to 32 in-flight requests, with a server connection cap as an outer limit. Cap password work at two concurrent jobs, and rate limit signup and sign in separately to 30 attempts per client IP and 10 per canonical email per 15 minutes. In-memory limits use bounded tables, expire entries, fail closed on capacity, and reset on restart. Include `Retry-After` on `429`.

Access logs contain request ID, route template, status, and duration. They exclude request bodies, email, passwords, and tokens. Startup fails before readiness on bad config, migrations, or provisioning. Shutdown stops admission, drains within ten seconds, and stops maintenance. The host supervisor limits total shutdown to 15 seconds. The runbook covers service startup, agent password rotation, online backups with SQLite's backup API, and restoring to a fresh path after checking integrity. The service owns neither certificates nor the proxy installation. [Uvicorn settings](https://uvicorn.dev/settings/), [SQLite backup API](https://www.sqlite.org/backup.html).

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| JSON HTTP routing, validation, and generated OpenAPI | FastAPI and its Pydantic models | REST |
| ASGI serving and graceful drain | Uvicorn | Entry point |
| Email syntax and canonical form | email-validator | Identity |
| Password hashing | argon2-cffi | Credentials |
| Tokens and digests | Python `secrets`, `hashlib` | Credentials |
| UTC, UUIDs, and lifecycle | Python `datetime`, `uuid`, `asyncio` | Entry point |
| SQLite and backup | Python `sqlite3` | SQLite and stores |
| Config, logging, and bounded workers | Python `os`, `logging`, `asyncio`, `concurrent.futures` | Configuration, REST, and entry point |

## Function Map

```powershell
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Python --kinds-Python=fmcv --exclude=__pycache__ <module-path>
```

Use `rg -n '^\s*(async\s+def|def|class)\s+' -g '*.py' <module-path>` where Universal Ctags is unavailable.
