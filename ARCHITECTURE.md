# Architecture

Ticket Desk is a single Node.js 26.15.0 process written in strict TypeScript. It serves a JSON API backed by SQLite on local disk. `main.ts` wires the service and starts HTTP and maintenance after configuration, migrations, and agent provisioning succeed. A same host reverse proxy terminates TLS.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| Entry | `main.ts` | Construction, startup order, and shutdown |
| REST | `server/rest/` | HTTP routes, request limits, authentication headers, response shapes, and Problem Details |
| Maintenance | `server/maintenance/` | Scheduling ticket closure and removal of expired sessions and rate limit records |
| Accounts | `services/accounts/` | Account and session rules, credential policy, and ports |
| Tickets | `services/tickets/` | Ticket visibility, comments, lifecycle, and storage port |
| Account store | `repositories/accounts/` | Account, session, and auth rate limit SQL and row decoding |
| Ticket store | `repositories/tickets/` | Ticket and comment SQL, keyset queries, and row decoding |
| Configuration | `infrastructure/config/` | Environment parsing and config validation |
| SQLite | `infrastructure/sqlite/` | Database connection and versioned migration runner |
| Crypto | `infrastructure/crypto/` | Password hashing and bearer token primitives |
| Logging | `pkg/logging/` | Structured logs and redaction |

Versioned SQL lives in `migrations/` beside the code and ships with the compiled service.

## Dependencies

```text
Entry → REST, Maintenance, Accounts, Tickets, Account store, Ticket store, Configuration, SQLite, Crypto, Logging
REST → Accounts, Tickets, Logging
Maintenance → Accounts, Tickets, Logging
Tickets → Accounts
Account store → Accounts, SQLite
Ticket store → Tickets, SQLite
```

Services declare their mandatory ports. `main.ts` supplies the repositories, crypto functions, clock, ID generation, and readiness probe once. Tickets imports the authenticated actor and account ID types from Accounts. SQLite transactions run synchronously with no network or password hashing inside them.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP | JSON, path/query values, and headers | Validated commands, domain values, bearer credentials | REST, using service constructors |
| HTTP | Service results and typed failures | JSON DTOs and RFC 9457 Problem Details | REST |
| SQLite | Bound parameters and returned rows | Domain values and explicit state variants | Respective repository, using service constructors |
| Startup | Environment values | Listener, database settings, and validated agent credentials | Configuration and Accounts |
| Cryptography | Password or raw bearer token | Versioned password digest or token digest | Crypto |

### Accounts and access

- Signup creates a customer. Email is an unverified account identifier. Accept ASCII email up to 254 characters with a conventional local part and dotted domain, trim surrounding whitespace, lowercase the whole address, and enforce uniqueness in SQLite. Passwords are 15 to 128 Unicode code points, at most 512 UTF-8 bytes, and are used exactly as entered. Reject invalid Unicode. Email verification, password reset, customer password changes, and account administration are outside this API.
- Use asynchronous scrypt with `N=131072`, `r=8`, `p=1`, `maxmem=256 MiB`, a 16 byte random salt, and a 32 byte digest. Store algorithm parameters with the digest and compare in constant time. At most two hash operations run concurrently. Refuse excess work with `429` and `Retry-After`. A nonexistent login uses a dummy digest with the same cost. Signup returns the same status and body for fresh and existing addresses, including the reserved agent address, and does equivalent hash work. Invalid login uses one response for an unknown address or wrong password. [OWASP password storage guidance](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html)
- Signup and login share a 30 attempt per IP and 10 attempt per normalized email quota in each fixed 15 minute UTC window. Consume both quotas atomically before hashing, and increment neither when either is exhausted. Store counters in SQLite, purge expired windows in batches, and enforce an edge request limit in the proxy. The proxy overwrites `X-Forwarded-For` with the socket peer address. The app accepts one valid IP from that header only on its private loopback listener. The proxy is the only permitted caller in production.
- Sign in issues an opaque 32 byte random base64url bearer token for 12 hours. Store only its SHA-256 digest and expiry. Authenticate against the current account role on each request, using `Authorization: Bearer`. Sign out revokes the presented token. Every protected request checks expiry at `now >= expiresAt`. Independent logins have independent tokens. [OWASP session guidance](https://cheatsheetseries.owasp.org/cheatsheets/Session_Management_Cheat_Sheet.html)
- `AGENT_EMAIL` and `AGENT_PASSWORD` are required secrets from the service environment. Provision exactly one agent before listening, with a unique role constraint. A customer collision or an email that differs from the configured agent in the existing database fails startup. An unchanged password preserves the account and sessions. Changing `AGENT_PASSWORD` and restarting updates the same account and revokes its sessions in one transaction. Agent identity and ticket assignments survive restarts.

### Tickets

| Action | Actor | Required state | Result |
| --- | --- | --- | --- |
| Open | Customer |  | `open`, unassigned |
| Take | Agent | `open` | `in_progress`, assigned to caller |
| Resolve | Assigned agent | `in_progress` | `resolved`, with a new UTC resolution timestamp |
| Reopen | Ticket owner | `resolved` and before expiry | `open`, clears assignment and current resolution timestamps |
| Close | Service | `resolved` and at or after expiry | `closed`, keeps assignment and resolution timestamp, records the deadline as `closedAt` |

The window lasts exactly 604,800,000 milliseconds from resolution. At equality the ticket is closed. The ticket service uses one transition function for the rules. Reads apply the closure rule even if closure has yet to be stored. Every mutation loads the current row, samples the clock inside the transaction, and applies authorization and state rules before writing. The expiry job runs one bounded pass before readiness and every 30 seconds thereafter. Each pass handles up to 100 due ticket IDs in deadline order, using one transaction per ticket and the same transition rule. Failed tickets roll back and get at most three attempts per pass. The pass continues with other IDs and keeps a scan position so a failing ID cannot indefinitely block later IDs. A later pass retries overdue rows. The deadline rule still applies to reads and writes during downtime or a failed pass.

Customers can list, read, and comment on their own tickets. Agents can list, read, and comment on any ticket. Either can comment while the ticket is open, in progress, or within its resolved window. Closed tickets and their comments are read only. Comments are append only. Title, description, and comment body are plain text, trimmed and required, with limits of 160, 4,000, and 2,000 Unicode code points respectively. Ticket and comment authors are returned as IDs. Unknown tickets and tickets outside a customer's view return the same `404`. On visible tickets, forbidden actors receive `403` and invalid transitions receive `409` with a specific reason. Mutations return their committed result. A retry of a create or comment after a lost response can create a duplicate. Clients must reconcile before retrying those calls.

### HTTP contract

Resource DTOs use camelCase, UUIDs, UTC ISO 8601 timestamps, and explicit `null` for unset ticket fields. A ticket has `id`, `title`, `description`, `status`, `ownerId`, `assigneeId`, `createdAt`, `updatedAt`, `resolvedAt`, `reopenUntil`, and `closedAt`. A comment has `id`, `ticketId`, `authorId`, `body`, and `createdAt`. Comments do not update ticket timestamps. Before resolution, `reopenUntil` is null. On closure, `closedAt` and `updatedAt` equal the deadline.

| Method and path | Request | Success |
| --- | --- | --- |
| `POST /v1/accounts` | `email`, `password` | `200` with `{ "accepted": true }` |
| `POST /v1/sessions` | `email`, `password` | `201` with `accessToken`, `tokenType` (`Bearer`), and `expiresAt` |
| `DELETE /v1/sessions/current` | Bearer token | `204` |
| `POST /v1/tickets` | `title`, `description` | `201` with ticket and `Location` |
| `GET /v1/tickets` | Optional `limit`, `cursor` | `200` with ticket page |
| `GET /v1/tickets/{id}` |  | `200` with ticket |
| `GET /v1/tickets/{id}/comments` | Optional `limit`, `cursor` | `200` with comment page |
| `POST /v1/tickets/{id}/comments` | `body` | `201` with comment |
| `POST /v1/tickets/{id}/take` |  | `200` with ticket |
| `POST /v1/tickets/{id}/resolve` |  | `200` with ticket |
| `POST /v1/tickets/{id}/reopen` |  | `200` with ticket |
| `GET /health/live` |  | `200` with `{ "status": "live" }` |
| `GET /health/ready` |  | `200` with `{ "status": "ready" }` when startup is complete and the database probe succeeds |

Ticket, comment, and signout routes require a bearer token. The proxy keeps health routes private. Paginated responses have `items` and nullable `nextCursor`. Pages default to 25 entries and cap at 100. Tickets sort newest first and comments oldest first. Opaque cursors encode a creation timestamp and ID, validate their version and scope, and are applied inside the caller's authorized query. Pagination reflects committed data at each request.

REST rejects unknown request fields and malformed input. JSON requests require `application/json`, UTF-8, and at most 32 KiB on the wire. Only identity content encoding is accepted. Empty body routes accept zero bytes. The service caps header size at 8 KiB and uses finite header, request, keep-alive, and socket deadlines. Responses use `Cache-Control: no-store`. Browser cross origin access is disabled by default. The proxy owns HTTPS, HTTP to HTTPS redirection, HSTS, and connection limits.

One formatter emits `application/problem+json` with `type` (`urn:ticket-desk:problem:<kebab-code>`), `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors` (an array with `field` and `message` for validation). Use `400` for bad input, `401` with `WWW-Authenticate: Bearer` for credentials, `403` for forbidden action, `404` for hidden resources or unknown paths, `405` with `Allow` for method mismatches, `409` for lifecycle conflicts, `413` for size limits, `415` for unsupported media, `429` with `Retry-After` for throttling, `503` for temporary storage unavailability, and `500` for unexpected failures. Ticket conflicts use stable codes including `ticket_not_open`, `ticket_not_in_progress`, `ticket_not_resolved`, and `ticket_closed`. If output has already started on a failed request, terminate the response. Transport failures before a request can be parsed may close the connection.

### Storage and operations

- SQLite owns `accounts`, `sessions`, `auth_rate_limits`, `tickets`, `comments`, and migration history. Use strict tables, foreign keys, parameterized statements, uniqueness, role and state checks, and indexes on ticket owner and creation order, comments by ticket and creation order, resolved tickets by resolution time, session expiry and account, and rate limit window. Store UTC millisecond integers. Keep state explicit and constrain its required fields. Updates that change state or add comments use a short write transaction so a ticket cannot change between validation and persistence. Use a single synchronous connection, WAL, `synchronous=FULL`, and a bounded busy timeout of 100 ms. Let transient lock contention fail as `503`. Apply ordered migrations transactionally and fail startup on a newer database or migration error.
- Bind to `127.0.0.1`, with `PORT` defaulting to `3000`. Require `DATABASE_PATH` as an absolute file path on a private, persistent local volume. Reject invalid or missing config before binding. Use 5 seconds for complete headers, 15 seconds for a complete request, 5 seconds for keep-alive, and 15 seconds for socket inactivity. On shutdown stop scheduling, stop accepting requests, drain for up to 15 seconds, destroy remaining connections, and close SQLite. Recover pending expiry work from stored timestamps after restart.
- Emit structured logs with generated request ID, method, route template, status, duration, and safe internal cause data when applicable. Exclude raw URLs, email addresses, body content, authorization headers, passwords, and tokens. Routine refusals are logged without stack traces. Treat backups as confidential. Back up daily and before schema upgrades using a consistent SQLite snapshot with app shutdown and a documented restart. Restore offline, verify integrity and permissions, and revoke all restored sessions before serving so a backup cannot revive a revoked token. Keep seven daily copies off host in encrypted storage with operator managed access.

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| HTTP and URL parsing | `node:http`, `URL` | REST |
| SQLite | `node:sqlite` `Database` | SQLite and both repositories |
| Password and token primitives | `node:crypto` | Crypto and Entry |
| Strict compilation and Node types | `typescript`, `@types/node` | Build only, pinned with the npm lockfile |

The deployment uses the installed Node 26.15.0 runtime and compiles ESM with `tsc`. Node's SQLite binding is a release candidate, so its API is confined to the SQLite adapter and repositories. All runtime dependencies ship with Node. [Node SQLite documentation](https://nodejs.org/api/sqlite.html), [Node crypto documentation](https://nodejs.org/api/crypto.html)

## Function Map

```powershell
rg -n '^(export )?(default )?(declare )?(abstract )?(async )?(function|const|let|class|interface|type|enum) \w+' --glob '*.ts' --glob '!*.d.ts' --glob '!dist/**' --glob '!node_modules/**' <module-path>
```
