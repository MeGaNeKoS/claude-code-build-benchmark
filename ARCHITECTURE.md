# Architecture

Room booking runs as one Go REST service on a bare host. A TLS reverse proxy forwards requests to the service over loopback. Execution starts in `main`, which calls the application composition root.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| main | `cmd/room-booking/` | Process entry |
| app | `app/` | Configuration, dependency construction, startup and shutdown |
| rest | `server/rest/` | HTTP routes, authentication adapter, request and response encoding |
| accounts | `services/accounts/` | Identity, passwords, sessions, admin provisioning and sign in limits |
| reservations | `services/reservations/` | Rooms, schedules, slots, bookings, waitlists, day views and export rules |
| accounts store | `repositories/accounts/` | Account queries, transactions and row mapping |
| reservations store | `repositories/reservations/` | Reservation queries, transactions and row mapping |
| sqlite | `infrastructure/sqlite/` | SQLite connection settings and embedded Goose migrations |

## Dependencies

```text
main -> app
app -> rest, accounts, reservations, accounts store, reservations store, sqlite
rest -> accounts, reservations
reservations -> accounts
accounts store -> accounts, sqlite
reservations store -> reservations, accounts, sqlite
```

Only these project imports are permitted. Services declare the store interfaces they consume. The composition root supplies concrete stores, time and randomness explicitly. Reservations consumes the typed account actor and owns its authorization rules.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| Startup | Environment and stop signals | Validated settings and one shutdown path | app |
| HTTP input | JSON, query, path and bearer header | Typed commands, filters and authenticated actor | rest via service constructors and authentication |
| HTTP output | Results and typed errors | JSON, Problem Details and streamed CSV | rest |
| Persistence | SQL rows and UTC epoch seconds | Typed identities, states and instants | Each store for its own rows |

**Runtime.** Open one local database, apply migrations, verify the configured IANA time zone against the value pinned in the database, then provision the configured admin before serving. Liveness reports that the process responds. Readiness requires completed startup and usable storage, and clears when shutdown begins. Interrupt and SIGTERM stop admission, drain active requests under a deadline, cancel work that exceeds it and close storage. Bound headers, JSON bodies, password hashing concurrency and request and server timeouts. Recover panics and keep serving. Log request ID, method, route, status and duration with secrets, bodies, raw queries and personal identifiers redacted. Truncate an already started response on failure.

**Storage.** Use WAL, foreign keys and a bounded busy timeout on every connection. Start mutating transactions in immediate mode. Obtain the write lock, read current time and state, recheck rules, then commit or roll back the whole change. Map busy storage to `503` without blind retries. Size the schema for tens of rooms and hundreds of bookings a day. Use embedded SQL migrations with explicit reversal or an explicit irreversible data boundary.

| Record | Fields and constraints | Query indexes |
| --- | --- | --- |
| Settings | Singleton key and pinned IANA time zone | Primary key |
| Accounts | ID, unique normalized email, role, password algorithm, rounds, salt and digest. At most one admin. | Unique email and partial unique admin role |
| Sessions | Unique token digest, account foreign key, expiry and optional revocation instant | Token digest and account ID |
| Sign in failures | ID, normalized email and failure instant. Email can be unknown. | Email and failure instant |
| Rooms | ID, display name, positive capacity and optional deletion instant. Active names are unique. | Partial unique active name |
| Opening ranges | Room foreign key, weekday, integer opening and closing hours with `0 <= open < close <= 24`. Enforce disjoint intervals per room and weekday on writes. | Room, weekday and opening hour |
| Bookings | ID, room and account foreign keys, slot start and end, creation instant, status and optional cancellation instant. Status and cancellation agree. End is exactly 3600 seconds after start. | Unique account and start for confirmed rows, room and start for slot counts, account and start for history, start and ID for export |
| Waitlist | Monotonic ID, room and account foreign keys and start. Unique room, start and account while row exists. | Room, start and ID for FIFO, account and start for own list, start for expiry cleanup |

**Accounts.** Trim and lowercase email before validating it. Signup creates members with unique email. Accept passwords of 12 through 128 Unicode code points and preserve their exact contents. Use standard Go PBKDF2 with HMAC SHA256, 600000 rounds and a random 16 byte salt. Store the algorithm, rounds, salt and derived digest. Compare digests in constant time and use a dummy hash for unknown emails. Bound concurrent hashes and run them outside write transactions. Generate 32 random bytes per bearer token. Store only its SHA256 digest, use a 24 hour absolute expiry and revoke only the current session on signout. Startup seeds exactly one configured admin. Fail startup on a mismatch with the stored admin email or a member collision. Changing the configured password atomically updates the admin hash and revokes all admin sessions.

Record sign in failures for known and unknown normalized emails in SQLite. The first five failures within a rolling 15 minute window return the same credential error. The sixth attempt is blocked even with correct credentials until the oldest failure expires. Return `429` with `Retry-After` rounded up in seconds. Success leaves earlier failures intact. Recheck the window inside the final write transaction after hashing and discard expired failures lazily. Apply no other rate limits.

**Slots and rooms.** Use the configured local calendar. Creating a booking, choosing a reschedule target and joining a waitlist require a strictly future start between today and today plus 30 calendar days, inclusive. Each booking takes one seat for one elapsed hour starting on a local hour. A room can have multiple nonoverlapping ranges per weekday within that day, with integer boundaries from 0 to 24. Generate real instants. Omit starts in gaps, distinguish repeated hours by their RFC 3339 offsets and use calendar arithmetic for days. Require the whole slot to be open. Omit irregular partial hours, including an elapsed hour that would end off the local hour.

Only the admin creates, edits or soft deletes rooms. Reject reductions or opening hour changes that would strand a future confirmed booking. Reject deletion while future confirmed bookings exist. Conflict details include the affected slot, its occupancy and the proposed change. Remove waitlist rows for closed slots or deleted rooms. On capacity increase, fill places with the same FIFO promotion used for cancellation. Signed in callers can list active rooms, read their weekly hours and view any local date, optionally filtered by room ID. Day views show slot counts and preserve past booked slots after edits or deletion, including when filtering by the deleted room's ID. The admin also sees the booking IDs and emails behind those counts.

**Bookings and waitlist.** A confirmed booking is unique per account and start instant across rooms. There is no per person quota. The owner alone can cancel or reschedule before start, including when the caller is the admin. Cancellation retains the row. Rescheduling updates the row and keeps its ID and creation instant across rooms. Reject full destinations and unchanged moves without losing the original booking. Cancellation and a move release the old seat and promote within the same transaction. Personal history includes confirmed and cancelled rows.

Join the waitlist only for a full room slot. Reject a duplicate in that slot and reject users who hold a booking at that instant. A user can join queues for multiple rooms. Owners can list and withdraw their entries. Lists omit position. Promotion walks increasing waitlist ID, drops users who now hold a booking at that instant and fills each available seat. Queries exclude an entry at its exact start instant. Remove expired rows lazily. Users see promotions in their own bookings. There are no notifications or admin overrides.

**Export.** The admin provides both local dates for an inclusive range and can filter by room, including a deleted room. Select confirmed and cancelled bookings by slot start and omit waitlist rows. Emit columns in order `booking id,room,slot start,slot end,email,status,created at,cancelled at`. Use the current room name and RFC 3339 local offsets for instants. Leave cancellation empty for confirmed rows. Encode with a CSV writer and guard spreadsheet formula prefixes after leading whitespace or control characters. Stream rows and truncate the response on a failure after output starts.

**HTTP.** The [backlog contract](BACKLOG.md#http-contract) defines the default route prefix, permissions, formats, response headers and problem codes. Use one RFC 9457 formatter with stable problem type and code, title, status, actionable detail, instance, request ID and an array of field errors. Credential failures include a bearer challenge. Keep internal causes in redacted logs. Metrics, tracing, OpenAPI, idempotency keys, backups and an audit log are outside service scope.

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| Runtime, configuration, lifecycle and logging | Go standard library | app, rest |
| HTTP and JSON | `net/http`, `encoding/json` | rest |
| CSV encoding | `encoding/csv` | rest |
| Local dates and IANA time zone | `time`, `time/tzdata` | app, reservations |
| Credentials | `crypto/pbkdf2`, `crypto/rand`, `crypto/sha256`, `crypto/subtle` | accounts |
| SQL connections and queries | `database/sql` | sqlite, accounts store, reservations store |
| SQLite driver | `modernc.org/sqlite` | sqlite |
| Embedded migrations | `embed`, `github.com/pressly/goose/v3` | sqlite |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' --exclude=bin --exclude=.scratch <module-path>
```
