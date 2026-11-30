# Architecture

Room booking service: an HTTP JSON API over one SQLite database, run as a single instance behind a TLS proxy. Execution starts in `cmd/server`, which loads configuration, migrates the database, makes sure the admin account exists, then runs the API and the hourly schedule until it is told to stop.

## Modules

| Module | Path | Owns | Tested through |
| --- | --- | --- | --- |
| cmd | `cmd/server/` | wiring, startup order, signal handling, graceful shutdown | a test that builds the binary, starts it on a temporary database, waits for readiness, sends an interrupt, and expects a clean exit |
| rest | `server/rest/` | HTTP routing, bearer token middleware, admin check, request decoding, JSON and CSV encoding, problem+json errors, request logs, panic recovery, health and readiness | `httptest` against the router wired with real services and stores on a temporary database |
| schedule | `server/schedule/` | running the hourly jobs at each top of the hour and once at startup | `schedule.Run` with a fake clock and fake jobs |
| accounts | `services/accounts/` | accounts, roles, email and password rules, password hashing, sessions and tokens, the sign-in throttle, admin bootstrap, email lookup by account | `accounts.Service` with a fake store and a fixed clock; rule functions by table tests |
| booking | `services/booking/` | rooms and opening hours, the hour grid in the system zone, bookings, the waitlist and promotion, the day view, export rows | `booking.Service` with a fake store and a fixed clock; rule functions by table tests |
| accounts store | `repositories/accounts/` | SQL and row mapping for accounts, sessions, and sign-in failures | queries against a temporary SQLite file |
| booking store | `repositories/booking/` | SQL and row mapping for rooms, bookings, and waitlist entries; the write transactions of booking | queries against a temporary SQLite file |
| config | `infrastructure/config/` | reading and checking configuration from the environment | `config.Load` with a fake environment lookup |
| sqlite | `infrastructure/sqlite/` | opening the database, connection settings, running migrations, telling a duplicate value and a busy database from other driver errors | opening and migrating a temporary file |
| migrations | `migrations/` | the SQL migration files, embedded | applied by the sqlite tests |

## Dependencies

cmd -> rest, schedule, accounts, booking, accounts store, booking store, config, sqlite
rest -> accounts, booking
booking -> accounts
accounts store -> accounts
accounts store -> sqlite
booking store -> booking
booking store -> sqlite
sqlite -> migrations

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP request | JSON body, path and query values | typed inputs of accounts and booking | rest |
| HTTP request | `Authorization: Bearer` token | `accounts.Caller` | rest, by calling accounts |
| HTTP response | domain values and product errors | JSON, problem+json, CSV | rest |
| Time on the wire | RFC 3339 instant with offset; `YYYY-MM-DD` date | `time.Time`; a local date in the system zone | rest parses, booking checks the grid |
| Database row | stored row | domain types | the store of that context |
| Environment | variables | `config.Config` | config |
| Secrets at rest | password; bearer token | PBKDF2 hash; SHA-256 hash | accounts |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| SQLite driver | `modernc.org/sqlite` through `database/sql` | sqlite, both stores |
| Migrations | `github.com/pressly/goose/v3`, files embedded with `embed` | sqlite, migrations |
| HTTP server and routing | `net/http` (`ServeMux` method and path patterns) | rest, cmd |
| Logging | `log/slog`, JSON to stdout | all, constructed in cmd |
| CSV | `encoding/csv` | rest |
| Password hashing | `crypto/pbkdf2` with `crypto/sha256` | accounts |
| Token hashing, constant time compare | `crypto/sha256`, `crypto/subtle` | accounts |
| Random tokens and IDs | `crypto/rand` | accounts, booking |
| Email syntax | `net/mail` | accounts |
| Time zone data | `time` with `time/tzdata` embedded | config, booking |
| Tests | `testing`, `net/http/httptest` | all |
| Lint | `golangci-lint` v2.15.0, built with go1.26.11 into `bin/` | development only |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' --exclude=bin <module path>
```

## Rules And Defaults

Every rule below has one owner, named in brackets.

### Toolchain and repository [cmd]

- Module path `roombooking`. `go.mod` declares `go 1.26.0` and `toolchain go1.26.11`; the installed go1.22.5 downloads that toolchain.
- Lint: `golangci-lint` v2 built with go1.26.11 into `bin/`, which `.gitignore` lists. The copy in `~/go/bin` is never used or rebuilt.
- Git: branch `main`, every commit signed, nothing pushed. One commit per accepted task. `ARCHITECTURE.md`, `backlog/`, and `.claude/` are listed in `.git/info/exclude`.
- No docker command is ever run.
- Tests use a temporary SQLite file per test and a fixed clock. `go test -race ./...` is the full run.

### Configuration [config]

All from the environment, checked at startup; the process exits nonzero naming the bad variable.

| Variable | Required | Default |
| --- | --- | --- |
| `ROOMBOOKING_LISTEN_ADDR` | no | `127.0.0.1:8080` |
| `ROOMBOOKING_DB_PATH` | yes | |
| `ROOMBOOKING_TIMEZONE` | yes, an IANA name such as `Europe/Berlin` | |
| `ROOMBOOKING_ADMIN_EMAIL` | yes | |
| `ROOMBOOKING_ADMIN_PASSWORD` | yes, must pass the password rule | |
| `ROOMBOOKING_LOG_LEVEL` | no | `info` |

### HTTP server [rest, cmd]

- Timeouts: read header 5 s, read 15 s, write 60 s, idle 120 s. Request body limit 64 KiB, refused with 413 before it is read whole.
- Graceful shutdown on interrupt and SIGTERM through one path: readiness turns 503, in-flight requests get 20 s, then connections are cut, then the database closes.
- A panic in a handler is logged with its stack and answered 500 when no output has started.
- Request log line per request: request ID, method, route pattern (never the raw path), status, bytes, duration. Each response carries `X-Request-Id`.
- `GET /healthz` is 200 while the process serves. `GET /readyz` is 200 when the database answers and the server is not shutting down, else 503. Both need no token.
- Errors are RFC 9457 `application/problem+json` with a stable `code` extension member; field errors carry an `errors` list of `{field, code}`. One formatter maps product errors to status codes. Refusals of a rule are 422, conflicts with current state 409, missing records 404, a missing or bad token 401, a non-admin on an admin route 403, the sign-in lock 429 with `Retry-After`, a busy or unreachable database 503.
- Times in responses are RFC 3339 in the system zone. Instants in requests must carry an offset.

### Storage [sqlite, stores]

- WAL journal, foreign keys on, busy timeout 5 s. Every write transaction takes the write lock when it begins, so a read that decides a write and the write itself never interleave with another writer.
- A booking write runs in one transaction: the store loads the state the rule needs, calls the service's decision function, and writes its outcome. Seat limits are enforced this way; one confirmed booking per person per hour is also a partial unique index, and one waiting entry per person per room slot likewise.
- Instants are stored as Unix seconds in UTC. IDs are 128 bit random values from `crypto/rand`, encoded as 26 base32 characters.
- Migrations run at startup before the server listens. A record is never hard deleted except expired sessions and old sign-in failures.

### Accounts [accounts]

- Email: trimmed, lowercased, a bare address that `net/mail` accepts, at most 254 characters. One account per email; signing up with a taken email is 409 `email_taken`.
- Password: 12 to 128 characters, counted as Unicode code points, any characters. PBKDF2 with HMAC SHA-256, 600,000 iterations, 16 byte random salt, 32 byte key; the stored value records the algorithm, iterations, and salt. Hashes are compared in constant time. At most as many hashes run at once as there are CPUs; the rest wait until their request deadline, then get 503.
- Sign up creates a member account and returns it; it does not sign in.
- Sign in returns a token: 32 random bytes, base64url without padding, valid 24 hours from issue, sent as `Authorization: Bearer`. Only its SHA-256 hash is stored. Sign out ends the session of the token it was called with. An expired or unknown token is 401.
- Sign-in throttle: failures are counted per normalized email, whether an account exists or not. With 5 failures in the last 15 minutes, every sign in for that email is refused with 429 `sign_in_locked` and `Retry-After` until the oldest of those failures is 15 minutes old; a refused attempt is not counted. A successful sign in clears the email's failures. A wrong password and an unknown email get the same answer, 401 `invalid_credentials`, and both run one hash, so timing does not tell them apart.
- Admin: exactly one, the account with `ROOMBOOKING_ADMIN_EMAIL`. At startup it is created when missing; when present, its password is set from config and it gets the admin role. Any other account holding the admin role becomes a member. The admin can also book like anyone.
- Signed in callers are `members` or the `admin`. Every route except sign up, sign in, health, and readiness needs a token.

### Rooms [booking]

- A room has a name (1 to 100 characters, unique among rooms not deleted, ignoring case), a capacity (1 to 500 seats), and opening hours per weekday: either closed, or an open hour and a close hour, whole hours with 0 ≤ open < close ≤ 24, in the system zone.
- Admin only: create, replace (`PUT`, the whole room), delete. Anyone signed in lists rooms and reads one. A deleted room is hidden from lists and refuses bookings and waitlist joins, but stays in bookings history and the export.
- A replace is refused with 409 `edit_strands_bookings` when any slot not yet started would hold more confirmed bookings than the new capacity, or would fall outside the new hours while holding a confirmed booking. The problem body lists those slots (at most 20, then a count).
- A delete is refused with 409 `room_has_future_bookings` while any slot not yet started holds a confirmed booking. Deleting ends the room's waiting entries as `dropped`.

### Hour grid [booking]

- A slot is a room and a start instant whose local time in the system zone is a whole hour; it lasts 60 minutes of elapsed time. A start that is not on the hour is 422 `slot_not_on_hour`.
- A slot is open when the local weekday of its start has opening hours and its local start hour h satisfies open ≤ h < close. A start outside that is 422 `slot_closed`.
- DST: the day view of a local date lists every slot starting on that date, so a spring forward day has one hour fewer and a fall back day has the repeated hour twice, as two slots with different instants. The weekday and hour are always those of the local start time.

### Bookings [booking]

- A booking takes one seat in one slot. States: `confirmed`, `cancelled`. One function owns the transition; `cancelled` is final.
- Booking is refused when: the room is missing or deleted (404 `room_not_found`), the start is off the hour or closed (422), the slot has started, start ≤ now (422 `slot_started`), the slot's local date is more than 30 days after today's local date (422 `slot_too_far_ahead`), the person holds a confirmed booking starting at the same instant in any room (409 `already_booked_this_hour`), or the confirmed bookings equal the capacity (409 `slot_full`).
- Only the owner cancels or reschedules, and only while start > now (422 `slot_started`). Another person's booking is 404 `booking_not_found`, so its existence is not revealed. Cancelling a cancelled booking is 409 `booking_cancelled`.
- Reschedule moves the booking to another slot, in the same room or another, keeping its ID, in one transaction: the new slot passes every booking rule, ignoring the booking being moved for the one per hour rule; on any refusal the old booking stays as it was. Moving to the slot it already holds is 422 `reschedule_unchanged`.
- Day view: `GET /v1/rooms/{id}/slots?date=YYYY-MM-DD` lists each open slot of that local date with start, end, capacity, and seats taken; for the admin each slot also lists its confirmed bookings with ID and email. Any date is accepted.
- `GET /v1/me/bookings?from=&to=` lists the caller's bookings, cancelled ones included, by start. Dates are local; defaults are today and today plus 30 days; the range is at most 366 days.

### Waitlist [booking]

- A waiting entry is one person waiting for one slot. States: `waiting`, then `promoted`, `withdrawn`, `dropped`, or `expired`, each final. One function owns the transitions.
- Joining is refused when the room is missing or deleted, the start is off the hour, closed, started, or too far ahead (same codes as booking), the slot has a free seat (409 `slot_has_free_seats`), the person holds a confirmed booking for that hour in any room (409 `already_booked_this_hour`), or already waits for that slot (409 `already_waiting`).
- The owner withdraws a waiting entry; another person's entry is 404 `entry_not_found`; an entry no longer waiting is 409 `entry_not_waiting`.
- `GET /v1/me/waitlist-entries?from=&to=` lists the caller's entries with state, with the same date defaults as bookings, and no position.
- Promotion: whenever a seat frees in a slot (a cancel, a reschedule away from it, or a capacity raise), in the same transaction, the oldest waiting entry by join time is taken. If its person holds a confirmed booking for that hour, it ends as `dropped` and the next one is taken; otherwise it becomes `promoted` and a confirmed booking is created for its person. This repeats while seats are free and entries wait.
- Whenever a person gains a confirmed booking for an hour (booking, rescheduling, or promotion), their other waiting entries for that hour end as `dropped`.
- Expiry: at each top of the hour and once at startup, every waiting entry whose slot has started ends as `expired`. The same run deletes expired sessions and sign-in failures older than 15 minutes. Running it twice does no harm.

### Export [booking, rest]

- `GET /v1/admin/bookings/export?from=YYYY-MM-DD&to=YYYY-MM-DD&room_id=` is admin only. `from` and `to` are required local dates, inclusive, at most 366 days apart; `room_id` is optional and may name a deleted room.
- It streams every booking whose slot starts in the range, cancelled ones included, waiting entries not, ordered by slot start, then room name, then creation.
- Columns, with a header row: `booking_id, room, slot_start, slot_end, email, status, created_at, cancelled_at`. Times are RFC 3339 in the system zone; `cancelled_at` is empty for a confirmed booking.
- Formula injection: a cell that starts with `=`, `+`, `-`, `@`, a tab, or a carriage return gets a leading `'`.
- Served as `text/csv; charset=utf-8` with `Content-Disposition: attachment; filename="bookings_<from>_<to>.csv"`. A failure after the first row is written cuts the response.

### API routes [rest]

| Method and path | Who |
| --- | --- |
| `POST /v1/accounts` (sign up) | anyone |
| `POST /v1/sessions` (sign in) | anyone |
| `DELETE /v1/sessions/current` (sign out) | signed in |
| `GET /v1/rooms`, `GET /v1/rooms/{id}`, `GET /v1/rooms/{id}/slots` | signed in |
| `POST /v1/rooms`, `PUT /v1/rooms/{id}`, `DELETE /v1/rooms/{id}` | admin |
| `POST /v1/bookings`, `GET /v1/me/bookings` | signed in |
| `POST /v1/bookings/{id}/cancel`, `POST /v1/bookings/{id}/reschedule` | owner |
| `POST /v1/waitlist-entries`, `GET /v1/me/waitlist-entries` | signed in |
| `POST /v1/waitlist-entries/{id}/withdraw` | owner |
| `GET /v1/admin/bookings/export` | admin |
| `GET /healthz`, `GET /readyz` | anyone |

### Not built

Email verification, password change or reset, account deletion, notifications, metrics, tracing, an OpenAPI document, idempotency keys, backups, an audit log, holidays and closures.
