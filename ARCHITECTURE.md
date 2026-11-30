# Architecture

Room booking service: one Go binary serving a JSON HTTP API over one SQLite database, run as a single instance behind a TLS proxy. Execution starts in `cmd/roombooking`, which loads configuration, calls `app.Build`, starts the HTTP server and the housekeeping job, and shuts both down on an interrupt or SIGTERM.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| cmd | `cmd/roombooking/` | process entry: config load, signal handling, start and graceful stop |
| app | `app/` | composition root: builds the database, stores, services, HTTP handler and job once |
| config | `infrastructure/config/` | reading and validating configuration from the environment |
| sqlite | `infrastructure/sqlite/` | opening the database with its pragmas and applying migrations |
| migrations | `migrations/` | the embedded SQL migration files |
| rest | `server/rest/` | routing, middleware, request decoding, response encoding, problem+json mapping, CSV encoding |
| jobs | `server/jobs/` | the housekeeping job that runs at each local hour boundary |
| accounts | `services/accounts/` | accounts, password rules and hashing, sessions and tokens, the failed sign in limit, the admin rule |
| scheduling | `services/scheduling/` | rooms, opening hours, the one hour slot grid, bookings, waitlist, promotion, day view, export rows |
| accounts store | `repositories/accounts/` | SQL and row mapping for accounts, sessions, sign in failures |
| scheduling store | `repositories/scheduling/` | SQL and row mapping for rooms, bookings, waitlist entries, and their write transactions |

## Dependencies

cmd -> app, config
app -> config, sqlite, rest, jobs, accounts, scheduling, accounts store, scheduling store
sqlite -> migrations
rest -> accounts, scheduling
jobs -> accounts, scheduling
scheduling -> accounts
accounts store -> accounts
scheduling store -> scheduling, accounts

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP request | JSON body, path and query values, bearer token | typed service inputs (`scheduling.SlotStart`, `accounts.Email`, IDs) | rest |
| HTTP response | service results and product errors | JSON bodies, `application/problem+json` | rest |
| CSV export | `scheduling.ExportRow` | CSV text with formula injection guard | rest |
| Environment | environment variables | `config.Config` | config |
| Database row | stored rows (UTC unix seconds, integers, text) | `accounts` and `scheduling` types | accounts store, scheduling store |
| Wall clock | absolute instants | local slot times in the system time zone | scheduling |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| HTTP routing and server | `net/http` (`ServeMux` method patterns) | rest, cmd |
| SQLite driver | `modernc.org/sqlite` | sqlite |
| Migrations | `github.com/pressly/goose/v3` with embedded files | sqlite, migrations |
| SQL access | `database/sql` | accounts store, scheduling store |
| Password hashing | `crypto/pbkdf2` with SHA-256 | accounts |
| Tokens and salts | `crypto/rand`, `crypto/sha256` | accounts |
| Email parsing | `net/mail` | accounts |
| JSON | `encoding/json` | rest |
| CSV | `encoding/csv` | rest |
| Logging | `log/slog` JSON handler to stdout | cmd, app, rest, jobs |
| Time zone data | `time/tzdata` embedded | cmd |
| Lint | `golangci-lint` v2.15.0, built with go1.26.11 into `bin/` | development |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' --exclude=bin <module path>
```

## Defaults

Decisions the requirements leave open, as they stand.

**Toolchain and repository.** `go.mod` says `go 1.26` with `toolchain go1.26.11`. Lint runs `bin/golangci-lint run ./...`; `bin/` is in `.gitignore`. The repository is on `main`, every commit is signed, nothing is pushed. One commit per accepted task. `backlog/` and `ARCHITECTURE.md` are listed in `.git/info/exclude`.

**Configuration.** Environment variables: `ROOMBOOKING_ADDR` (default `127.0.0.1:8080`), `ROOMBOOKING_DB_PATH` (required), `ROOMBOOKING_TIMEZONE` (required, IANA name), `ROOMBOOKING_ADMIN_EMAIL` and `ROOMBOOKING_ADMIN_PASSWORD` (required). A missing or invalid value stops startup with a nonzero exit naming the variable.

**HTTP server.** Read header timeout 5 s, read timeout 15 s, write timeout 30 s, idle timeout 60 s, request body limit 64 KiB. JSON bodies refuse unknown fields and trailing data. Shutdown drains in flight requests for up to 15 s. A panic is logged with its stack and answered 500 when nothing was written. `X-Forwarded-For` is not trusted or used.

**Request logs.** One JSON line per request: request id, method, route pattern, status, duration in ms, response bytes, remote address. The request id is generated and returned in `X-Request-Id`. Tokens, passwords, bodies and query strings are never logged.

**Health.** `GET /healthz` answers 200 while the process runs. `GET /readyz` answers 200 when the database answers a ping within 2 s, else 503. Neither needs a token.

**Errors.** Every refusal is `application/problem+json` with `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors`. `type` is `urn:roombooking:problem:<code in kebab case>`, `instance` is `/problems/<request id>`, and `errors` is always an array of `{field, code, detail}`, which is how `invalid_field` names its field. A 401 also sends `WWW-Authenticate: Bearer`. Malformed input is 400, a missing or invalid token 401, a non admin on an admin route 403, an unknown or not owned record 404, a refusal because of current state 409, a rule about the requested time or value 422, a locked sign in 429. Codes: `invalid_request`, `invalid_field`, `unauthenticated`, `forbidden`, `room_not_found`, `booking_not_found`, `email_taken`, `invalid_credentials`, `sign_in_locked`, `room_name_taken`, `slot_not_on_grid`, `slot_started`, `slot_beyond_horizon`, `outside_opening_hours`, `slot_full`, `already_booked_that_hour`, `seats_available`, `already_waiting`, `booking_cancelled`, `same_slot`, `room_edit_strands_bookings`, `room_has_future_bookings`, `export_range_too_long`, `route_not_found` (404), `method_not_allowed` (405), `request_too_large` (413), `internal_error` (500), `not_ready` (503).

**Accounts.** Email is trimmed, lowercased, at most 254 characters, and must parse with `net/mail` as a bare address. Password length 12 to 128 counts Unicode code points. PBKDF2 SHA-256, 600 000 iterations, 16 byte salt, 32 byte key, stored with its parameters. At most as many hashes run at once as `GOMAXPROCS`; the rest wait within their request's deadline. Sign up returns the account and does not sign in. Signing up with a taken email is refused with `email_taken`.

**Sessions.** A token is 32 random bytes, base64url, sent as `Authorization: Bearer`. Only its SHA-256 is stored. It expires 24 h after sign in, fixed. Sign out deletes that session.

**Failed sign in limit.** Each failure is stored with the normalized email and time, also for an email with no account. With 5 failures in the last 15 minutes, sign in for that email is refused with `sign_in_locked` before the password is checked, until the oldest of those ages out. A successful sign in clears that email's failures. An unknown email runs a hash against a fixed dummy so a hit and a miss take the same time and get the same answer.

**Admin.** The admin is the account whose email equals `ROOMBOOKING_ADMIN_EMAIL`. At startup that account is created with the configured password when it does not exist, and left unchanged when it does. The admin books like anyone else.

**Rooms.** Name 1 to 100 characters, unique among rooms not deleted, compared case insensitively. Capacity 1 to 500. Opening hours are a map from weekday name (`monday` to `sunday`) to `{"open": h, "close": h}` with `0 <= open < close <= 24`; a missing weekday is closed. Edit replaces name, capacity and hours whole. A capacity increase promotes waiters into the new seats in each future slot. A deleted room answers 404 everywhere except in the export.

**Slot grid.** A slot is one hour starting on a local hour boundary in the system time zone, given as an RFC 3339 time with any offset. Its end is its start plus one hour. A slot is open when its local start hour is within the weekday's `[open, close)`. On a fall back day the repeated hour is two slots; on a spring forward day the missing hour has no slot.

**Bookings.** "Not started" means slot start after now; "30 days ahead" means slot start no later than now plus 30 calendar days in the system time zone. Reschedule keeps the booking id and moves it; moving to its current room and slot is refused with `same_slot`. Someone else's booking answers 404. Cancel sets `cancelled_at`; a booking is never deleted. "My bookings" lists confirmed bookings whose slot has not ended, by slot start.

**Waitlist.** Entries are `waiting`, `promoted`, `skipped`, or `expired`. Joining twice for the same room and slot is refused with `already_waiting`. Waiting for several rooms in the same hour is allowed; the skip rule settles it at promotion. "My waitlist" lists waiting entries for slots not started.

**Concurrency.** SQLite in WAL mode with `busy_timeout` 5000 and foreign keys on. Every write transaction takes the write lock when it begins, so the seat count check and the insert are serialized. A partial unique index allows one confirmed booking per account per slot start, and one waiting entry per account, room and slot.

**Storage.** Times are stored as UTC unix seconds. IDs are integer row ids. Migrations run at startup and each has a down step.

**Housekeeping.** At startup and at each local hour boundary the job expires waiting entries whose slot has started, deletes expired sessions, and deletes sign in failures older than 15 minutes. Each step is a single statement, so a run interrupted or repeated does no harm.

**Day view.** `GET /rooms/{id}/days/{date}` with a local date `YYYY-MM-DD`, any date. Each open slot gives start, end, capacity and seats taken; for the admin, also the emails of the bookers.

**Export.** `GET /admin/exports/bookings.csv?from=&to=&room_id=`: local dates inclusive, `from <= to`, at most 366 days, `room_id` optional and may name a deleted room. Rows ordered by slot start, room name, created at. Times in RFC 3339 in the system time zone; `cancelled_at` empty when not cancelled. A cell starting with `=`, `+`, `-`, `@`, tab or carriage return gets a leading `'`. The response streams as `text/csv` with an attachment filename.
