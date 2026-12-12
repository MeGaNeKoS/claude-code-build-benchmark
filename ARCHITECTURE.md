# Architecture

One Go process serves a JSON API behind a TLS proxy on a bare server. It starts in `main.go`, opens a local SQLite file, runs migrations, provisions one admin and starts HTTP. The workload is tens of rooms and hundreds of bookings a day.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| main | `main.go` | Process exit and startup errors |
| app | `app/` | Construction, startup order, clock and shutdown |
| rest | `server/rest/` | Routing, authentication boundary, JSON, CSV, errors, probes and request logs |
| accounts | `services/accounts/` | Credentials, sessions, admin bootstrap and sign in policy |
| booking | `services/booking/` | Rooms, local slots, reservations, queue transitions, visibility and export selection |
| account store | `repositories/accounts/` | Account, token and failure persistence |
| booking store | `repositories/booking/` | Room and reservation queries, queue order, snapshots and write transactions |
| config | `infrastructure/config/` | Environment validation |
| database | `infrastructure/database/` | SQLite connections, schema version and readiness |
| migrations | `migrations/` | Embedded, ordered Goose SQL migrations |

## Dependencies

```text
main -> app
app -> config, database, account store, booking store, accounts, booking, rest
rest -> accounts, booking
booking -> accounts
account store -> accounts, database
booking store -> booking, accounts, database
database -> migrations
```

Only listed project imports are allowed. Services define storage interfaces and own decisions. Booking takes the authenticated account ID and role. Room changes and seat allocation share one transaction boundary because either can change availability.

## Boundaries

| Where | Input | Result | Owner |
| --- | --- | --- | --- |
| Startup | Environment | Validated settings | config |
| HTTP | JSON, path, query, bearer token | Typed requests and authenticated principal | rest with accounts and booking |
| Calendar | Local dates, weekly hours, offset timestamps | Valid slot instants | booking |
| Storage | SQL values | Service records and typed failures | account store, booking store |
| Responses | Authorized results or service errors | JSON, CSV or Problem Details | rest |
| Operations | Request outcome | Redacted structured log | rest |

### Process and storage

Require `TIME_ZONE` (IANA name), `ADMIN_EMAIL` and `ADMIN_PASSWORD`. Default `LISTEN_ADDR` to `127.0.0.1:8080` and `DB_PATH` to `data/booking.sqlite`. Restrict the data directory to the service account. Persist the zone name on first use and reject a different name on restart to prevent reinterpretation of existing hours. Invalid settings, schema errors or an admin conflict stop startup before listening.

Use SQLite WAL, full synchronous writes, foreign keys on every connection, a five second busy timeout, one writer and up to four readers. Begin writes with `BEGIN IMMEDIATE` before reading occupancy or time. Check the clock again before allocating or releasing a seat. Commit all affected rows together. Roll back on error, cancellation or panic. Return 503 on unavailable storage or exhausted lock wait. Never replay a write automatically. After an ambiguous disconnect the client reads its bookings before retrying.

| Data | Keys and constraints |
| --- | --- |
| settings | One row for the system zone |
| accounts | Integer ID, unique canonical email, password parameters, salt, digest, role. Unique partial index for the admin |
| sessions | Token digest primary key, account reference, indexed expiry |
| sign_in_failures | Canonical email and failure instant indexed together, expiry cleanup by time |
| rooms | Stable integer ID, unique name including retired rooms, positive capacity, nullable deletion instant |
| opening_hours | Room, ISO weekday and start hour key, exclusive end hour. Disjoint spans within 0 through 24 |
| bookings | Integer ID, owner, room, slot start, creation instant, status and cancellation instant consistent with status. Unique confirmed owner and start. Index room, start and status, plus owner and start |
| waitlist | Increasing integer ID for queue order, owner, room and start. Unique owner, room and start. Index room, start and ID, plus owner and start |

Use UTC Unix seconds for slot boundaries and precise UTC instants for events and deadlines. Slot end is derived. Count confirmed rows inside the write transaction. Keep bookings and cancelled records indefinitely. Foreign keys preserve room and account links. Expired sessions, failures and waiters are logically absent at the deadline. Prune stale rows on startup and subsequent relevant writes. No background worker is needed.

### Accounts

Public signup creates a member. Trim and lowercase email, require a bare ASCII mailbox with a domain, at most 254 bytes. Reject display names and controls. Passwords are 12 through 128 Unicode code points, preserved exactly. Use a fresh 16 byte random salt, PBKDF2 with HMAC SHA256, [600,000 iterations](https://cheatsheetseries.owasp.org/cheatsheets/Password_Storage_Cheat_Sheet.html) and a 32 byte result. Store parameters and compare in constant time. Limit concurrent derivations to available Go execution capacity.

Create the configured admin on an empty installation. On restart require the same canonical admin email. Never elevate a member. A changed configured password rotates the admin password and revokes that account's sessions atomically. Admins can book as themselves. No account management API, email verification or password reset.

Serialize sign ins per canonical email within the single process. Use equivalent password work for unknown emails and the same 401 response. Persist failures for known and unknown emails. Five failures in the preceding rolling 15 minutes block further attempts with 429 and `Retry-After` until the oldest falls out. Blocked attempts never extend the window. Success leaves recent failures counted. No other rate limits.

Issue 32 random bytes encoded as unpadded URL safe base64 once at sign in. Store only the SHA256 digest of the random bytes. Each bearer session expires after exactly 24 hours without renewal. Sign out revokes only the presented session. Multiple sessions are allowed.

### Calendar and rooms

The system clock defines today in the configured zone. Allow starts strictly after now through the end of local date today plus 30 calendar days, inclusive. Apply this to booking, moving and joining. Schedules remain readable outside that window. The start instant closes cancellation, moves, promotion and queue membership.

Generate real local hour boundaries for the requested date, including the next midnight as an end. Each slot lasts exactly 3600 elapsed seconds and both ends must be on the local hour. A missing spring hour has no start. Both occurrences of a repeated hour have distinct offsets and count independently. For example, a spring slot can run from 01:00 to 03:00 and a fall slot from the first 01:00 to the second 01:00. Omit any slot crossing a fractional clock shift that would end off the grid. Use local start labels for opening hours. Never assume a day lasts 24 hours.

Accept slot starts as RFC 3339 with the actual local offset, matching an offered instant and wall time. Return all timestamps with the configured zone's offset at that instant. Dates use YYYY-MM-DD. Intervals include their start and exclude their end.

Room names are trimmed, unique, case sensitive, 1 through 100 characters without controls. Each weekday has zero or more disjoint whole hour spans. An omitted day is closed. Midnight at the end is 24. No exceptions or overnight spans. An edit replaces supplied fields, including the entire weekly schedule when supplied.

Reject edits that close a future confirmed slot or reduce capacity below its confirmed count. Identify the first affected slot, occupancy and proposed limit or closure. Reject soft deletion with any future confirmation. Running slots finish unchanged. Retired rooms disappear from active browsing and remain available to historical records and admin exports. A queue alone never blocks an edit or deletion. Drop entries for removed slots and retired rooms. Fill newly available seats on capacity increases.

### Booking and queue

One owner reserves one seat in one room for one slot. A person can hold one confirmed booking per instant across all rooms, without a total quota. Only the owner may cancel or move a future confirmation, including when the caller is an admin. Cancellation records the time and retains the row. Rescheduling updates the same ID and preserves creation time. Reject an unchanged destination. Exclude the source from the owner's conflict check on a same hour move.

Validate the destination before moving. A full destination refuses the move and leaves the original untouched. Joining a queue is a separate request and still requires no confirmed booking at that hour. A person keeping a seat cannot queue for another room at that same hour.

Join only a full, open future slot. Reject duplicates. Allow simultaneous waits in different rooms for the same hour. Owners can withdraw. A subsequent confirmation elsewhere leaves existing waits in place until considered or expired. For each freed seat, take entries in increasing ID order, delete each inspected entry, skip owners already booked that hour and confirm the first eligible owner. Repeat while seats remain. Run promotion inside the cancellation, move or capacity increase transaction. Promotion creates a normal booking. People see their own waits without position and their confirmations in their bookings. No notifications.

### HTTP contract

All application paths below use `/v1`. Require a bearer session except for signup and sign in. Use positive integer IDs, strict JSON objects and `Cache-Control: no-store`. Reject unknown fields. Personal lists use ascending ID cursors, default 50 and maximum 200. A room day returns all open slots in instant order.

| Method and path | Behavior |
| --- | --- |
| POST /accounts, POST /sessions, DELETE /sessions/current | Register, sign in, sign out |
| GET /rooms, GET /rooms/{id} | Active rooms, capacity and weekly hours |
| GET /rooms/availability?start= | Active rooms with free seats for one valid future hour |
| GET /rooms/{id}/schedule?date= | Local slot start, end, capacity and taken count. Admins also see confirmed emails |
| POST /rooms, PATCH /rooms/{id}, DELETE /rooms/{id} | Admin creation, edit and retirement |
| POST /bookings, GET /bookings, GET /bookings/{id} | Reserve by room ID and start, list own records including cancellations, read own record |
| PATCH /bookings/{id}, DELETE /bookings/{id} | Move to a room and start, cancel |
| POST /waitlist, GET /waitlist, DELETE /waitlist/{id} | Join by room and start, list own active entries, withdraw |
| GET /admin/bookings.csv?from=&to=&room_id= | Admin export by local slot date and room |

Return 201 for creation, 200 for reads and edits, 204 for successful deletes. One HTTP formatter returns RFC 9457 Problem Details with stable code, clear detail, request ID and field errors. Hide other owners' records behind 404. Never return SQL or credential details.

| Status | Representative refusals |
| --- | --- |
| 400 | Invalid email, password length, date, offset, hour, capacity, weekly span, range, unchanged destination or start beyond the horizon |
| 401, 403 | Invalid credentials or session, authenticated member requesting admin access |
| 404 | Missing, retired or inaccessible resource |
| 409 | Duplicate email or room, closed slot, started slot, room full, personal conflict, cancelled booking, duplicate wait, free seats or stranded bookings |
| 429 | Sign in window blocked |
| 500, 503 | Unexpected failure, unavailable dependency |

For example, `room_full` says “All 8 seats are taken. You can join the waitlist.” A refused move also states that the original booking remains. A personal conflict takes precedence over a full room.

### CSV and operations

Require inclusive local dates from and to, at most 366 dates. Optional room ID selects one room, omitted means all including retired rooms. Read one snapshot ordered by slot start, room ID and booking ID. Use current room name, status `confirmed` or `cancelled`, blank cancellation time for confirmations, and this exact UTF8 header.

```text
booking id,room,slot start,slot end,email,status,created at,cancelled at
```

Stream only booking rows. Apply [spreadsheet formula protection](https://owasp.org/www-community/attacks/CSV_Injection) to untrusted text before CSV encoding. Reject embedded control characters at input. Prefix risky cells with a tab inside the quoted field, checking leading whitespace and full width variants of =, +, minus and @. The tab remains in the CSV. Abort a partial stream on failure and log the outcome.

Public `GET /health` reports process liveness. `GET /ready` returns 200 only after bootstrap with responsive storage and 503 while draining or unavailable. Log request ID, method, route pattern, status, elapsed time and response size using structured logs. Omit bodies, query strings, credentials, tokens and email. Recover handler panics. Bound headers and JSON bodies to 64 KiB each, header reads to 5 seconds, reads to 15 seconds, writes to 60 seconds and idle connections to 60 seconds. Interrupt and SIGTERM share one shutdown path. Mark unready, stop accepting, drain for up to 30 seconds, cancel remaining work and close storage.

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| Toolchain | Go 1.26, pinned to go1.26.11 | All modules |
| SQL and SQLite | `database/sql`, `modernc.org/sqlite` | database and stores |
| Schema | `github.com/pressly/goose/v3`, `embed` | database, migrations |
| HTTP and serialization | `net/http`, `encoding/json`, `encoding/csv` | rest |
| Credentials | `crypto/pbkdf2`, `crypto/rand`, `crypto/sha256`, `crypto/subtle`, `encoding/base64`, `net/mail` | accounts |
| Local time | `time`, `time/tzdata` | app, config, booking |
| Operations | `log/slog`, `context`, `os/signal`, `syscall` | app, rest |

All other application facilities use the standard library. Build golangci-lint with go1.26.11 into ignored `bin/` and invoke that path explicitly. Leave the shared installation untouched.

## Function Map

Replace `<module path>` with one directory from the module table.

```text
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' --exclude=bin --exclude=.scratch <module path>
```
