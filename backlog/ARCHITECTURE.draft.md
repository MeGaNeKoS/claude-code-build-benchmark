# Architecture

Room booking service: one Go process serving a JSON HTTP API over one SQLite file, run as a single instance on a bare server behind a proxy that terminates TLS. Execution starts in `main.go`, which loads the configuration, calls `app.Build`, and serves until an interrupt or SIGTERM. The behavior tests in `tests/` call `app.Build` the same way, on a fresh SQLite file in a temporary folder, with a clock they control.

## Modules

| Module | Path | Owns | Tested through |
| --- | --- | --- | --- |
| main | `main.go` | reading the environment, signal handling, serving and graceful shutdown | a test that runs the built binary and interrupts it |
| app | `app/` | building the program once: database, migrations, admin account, services, HTTP handler | every behavior test, which builds through it |
| config | `infrastructure/config/` | parsing and validating the environment variables | the startup tests in `tests/server` |
| sqlite | `infrastructure/sqlite/` | opening the database file, connection settings, running migrations, transactions | every behavior test, on a real file |
| migrations | `migrations/` | the embedded goose SQL migrations | every behavior test, which migrates a fresh file |
| rest | `server/rest/` | routes, HTTP server limits, bearer token reading, JSON decoding and encoding, problem+json errors, CSV encoding and formula neutralization, request logs, panic recovery, health and readiness | its routes |
| accounts | `services/accounts/` | users, roles, email and password rules, PBKDF2 hashing, session tokens, the sign in throttle, the configured admin | the account routes; a table test of the email and password rules |
| booking | `services/booking/` | rooms, opening hours, the hour grid in the system time zone, bookings and their states, the waitlist and promotion, every booking refusal, the day view, the export listing | the room, booking, waitlist, and export routes; table tests of the grid, opening hours, and booking state rules |
| accounts store | `repositories/accounts/` | SQL and row mapping for users, sessions, and sign in failures | the account routes |
| booking store | `repositories/booking/` | SQL and row mapping for rooms, bookings, and waitlist entries, and the transactions their writes run in | the room, booking, waitlist, and export routes |
| test harness | `tests/testapp/` | building the program for a test, a controllable clock, signed in test clients | used by every test package |

Behavior tests live in `tests/server`, `tests/accounts`, `tests/rooms`, `tests/bookings`, `tests/waitlist`, and `tests/export`, as `<area>_positive_test.go` and `<area>_negative_test.go` pairs.

## Dependencies

main -> app, config, rest
app -> config, sqlite, migrations, rest, accounts, booking, accounts store, booking store
sqlite -> migrations
rest -> accounts, booking
booking -> accounts
accounts store -> accounts, sqlite
booking store -> booking, accounts, sqlite
test harness -> app, config, rest

No other edge is allowed. Services import no store, no `rest`, and no `database/sql`: each declares the store it needs as an interface, and `app` hands it the implementation. `booking` imports `accounts` only for its identity types (`UserID`, `Caller`, `Role`) and declares an interface for the email lookup it needs. The two stores never import each other.

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| Environment | text variables | `config.Config` with a loaded `*time.Location` | config |
| HTTP request body and path | JSON and path text | validated service inputs (`accounts.Email`, `booking.RoomID`, `booking.Slot`, ...) | rest decodes shape; the owning service validates rules |
| Authorization header | bearer token text | `accounts.Caller` | rest reads the header; accounts resolves it |
| Product error | typed service error | RFC 9457 `application/problem+json` with a stable `code` | rest, in one mapper |
| Instant on the wire | RFC 3339 with offset | `time.Time`, then `booking.Slot` checked on the hour in the system zone | rest parses; booking checks the grid |
| Database row | stored row (instants as Unix seconds, UTC) | service types | each store |
| Export | `booking.ExportRow` | CSV cells, formula neutralized, RFC 4180 quoted | rest |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| SQLite driver | `modernc.org/sqlite` | sqlite |
| Migrations | `github.com/pressly/goose/v3` | sqlite, migrations |
| HTTP routing and serving | `net/http` (method and path patterns) | rest, main |
| Logging | `log/slog`, JSON handler | main, app, rest |
| Password hashing | `crypto/pbkdf2` with SHA-256 | accounts |
| Random tokens | `crypto/rand`, passed in as an `io.Reader` | accounts |
| Token hashing | `crypto/sha256` | accounts |
| CSV | `encoding/csv` | rest |
| Time zone data | `time/tzdata`, imported by main | main |
| Lint (tool) | golangci-lint v2, built with go1.26.11 into `bin/`, version recorded in the setup task | development |
| Toolchain | Go 1.26, pinned to go1.26.11 in `go.mod` | all |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' --exclude=bin <module path>
```

## Defaults

Decisions taken where the requirements are silent.

**Configuration.** Environment variables: `ROOMBOOKING_LISTEN_ADDR` (default `127.0.0.1:8080`), `ROOMBOOKING_DB_PATH` (required), `ROOMBOOKING_TIME_ZONE` (required, an IANA name), `ROOMBOOKING_ADMIN_EMAIL` and `ROOMBOOKING_ADMIN_PASSWORD` (required), `ROOMBOOKING_LOG_LEVEL` (default `info`). A missing or invalid value stops startup with a nonzero exit naming the variable.

**Database.** WAL journal, foreign keys on, a busy timeout of 5 seconds. Every write that checks capacity or a per person rule runs in one immediate transaction, so writes are serialized and two writers can never both take the last seat. One confirmed booking per person per slot start is also a partial unique index. Migrations run at startup before the server listens, and each one has a down step.

**API.** Routes are under `/v1`. Requests and responses are JSON; bodies over 64 KiB are refused with 413. IDs are integers. Every error is problem+json with `type`, `title`, `status`, `detail`, and a stable `code`; field validation errors also list each field and what is wrong with it. 400 is a body that is not valid JSON, 401 is no valid token, 403 is signed in but not allowed, 404 is a missing or hidden record, 409 is a refusal because of current state, 422 is a well formed request that breaks a rule, 429 is the sign in throttle.

| Route | Who | Does |
| --- | --- | --- |
| `POST /v1/accounts` | anyone | sign up |
| `POST /v1/sessions` | anyone | sign in, returns token and expiry |
| `DELETE /v1/sessions/current` | signed in | sign out |
| `GET /v1/me` | signed in | own id, email, role |
| `GET /v1/rooms`, `GET /v1/rooms/{roomID}` | signed in | live rooms |
| `POST /v1/rooms`, `PUT /v1/rooms/{roomID}`, `DELETE /v1/rooms/{roomID}` | admin | create, replace, soft delete |
| `GET /v1/rooms/{roomID}/days/{date}` | signed in | the day view |
| `POST /v1/bookings` | signed in | book a seat |
| `GET /v1/me/bookings` | signed in | own confirmed bookings whose slot has not ended |
| `POST /v1/bookings/{bookingID}/cancel` | owner | cancel |
| `POST /v1/bookings/{bookingID}/reschedule` | owner | move to another slot or room |
| `POST /v1/waitlist` | signed in | join a slot's waitlist |
| `GET /v1/me/waitlist` | signed in | own entries for slots not started, no position |
| `GET /v1/admin/bookings.csv` | admin | the export |
| `GET /healthz`, `GET /readyz` | anyone | liveness, readiness |

**HTTP server.** Read header timeout 5 s, read timeout 15 s, write timeout 60 s, idle timeout 120 s. Graceful shutdown waits up to 15 s for requests in flight, then cuts the rest. Readiness answers 503 once shutdown has started and when the database does not answer. A panic in a handler is logged and becomes a 500. Each request logs one JSON line: request id, method, path, status, duration, bytes written; caller controlled text in a log line is truncated to 200 bytes.

**Accounts.** An email is trimmed and lowercased, must parse as a single bare address, and is at most 254 bytes. A password is 12 to 128 Unicode characters and is never trimmed. PBKDF2 uses SHA-256, 600,000 iterations, a 16 byte random salt, and a 32 byte key; at most 4 hashes run at once and the rest wait. Sign up with a taken email is refused with 409 `email_taken`: without email verification the service cannot hide that an address exists. Sign in with an unknown email and with a wrong password give the same 401 `invalid_credentials`, and an unknown email still runs one hash so the timing matches. A token is 32 random bytes, base64url encoded, stored only as its SHA-256 hash, valid 24 hours from sign in; sign out deletes it; a user's expired tokens are deleted at their next sign in.

**Sign in throttle.** Failures are stored per normalized email, so they survive a restart and count for unknown emails too. Once an email has 5 failures in the last 15 minutes, every sign in for it, correct password included, is refused with 429 `too_many_attempts` and a `Retry-After` header until the oldest of those 5 is 15 minutes old. A successful sign in clears that email's failures.

**Admin.** At startup the account for `ROOMBOOKING_ADMIN_EMAIL` is created if absent, given the admin role, and given the configured password. Any other account holding the admin role loses it, so there is exactly one admin. Sign up never creates an admin. The admin books, cancels, and reschedules like anyone else and can only cancel or reschedule their own bookings.

**Time.** One time zone, from config, for the hour grid, opening hours, the day view, and the CSV. A slot is one hour starting on a local hour and is identified by its start instant, stored in UTC; its end is the start plus one hour. On a spring forward day the skipped local hour has no slot; on a fall back day the repeated local hour is two slots, each with its own instant. "At most 30 days ahead" means a slot start no later than now plus 720 hours. "Already started" means a slot start at or before now.

**Rooms.** A name is 1 to 100 characters after trimming, unique among live rooms ignoring case. Capacity is 1 to 500. Opening hours give each weekday either closed or an open hour 0 to 23 and a close hour 1 to 24 with open before close; a slot is inside when its local start hour is at least open and below close. An edit replaces the whole room. An edit is refused with 409 `room_edit_strands_bookings`, and the number of affected bookings, when a confirmed booking for a slot not yet started would fall outside the new hours or a slot not yet started would hold more confirmed bookings than the new capacity. A capacity increase promotes waiters into the new seats. Delete is refused with 409 `room_has_future_bookings` while a confirmed booking for a slot not yet started exists; otherwise the room is marked deleted, its name is free again, it is hidden from listings, booking, waitlist, and the day view (404), and its bookings stay in the export under its name.

**Bookings.** A booking is `confirmed` or `cancelled`; cancel is the only transition and is refused for a cancelled booking. Reschedule moves a confirmed booking in place: the id and `created_at` stay, the room and slot change. Rescheduling to the slot and room it already holds is refused with 422 `same_slot`. Moving to another room in the same hour is allowed. A booking that is not the caller's answers 404, the same as a missing one. Refusal codes: `start_not_on_the_hour`, `slot_started`, `beyond_booking_window`, `outside_opening_hours`, `room_not_found`, `slot_full`, `already_booked_this_hour`, `booking_not_found`, `booking_cancelled`, `same_slot`.

**Waitlist.** An entry is one row per person, room, and slot, ordered by the time it joined. Joining is refused with `slot_has_free_seats`, `already_booked_this_hour`, `already_waitlisted`, and the slot refusals above. Promotion runs in the same transaction as the cancel, reschedule, or capacity increase that frees the seat: the earliest entry becomes a confirmed booking and is deleted; an entry whose person already holds a booking that hour is deleted and the next one is tried. An entry for a slot that has started is never promoted and is not listed; it needs no job to end it.

**Export.** `from` and `to` are local dates, both required, inclusive, `to` not before `from`, at most 366 days apart; `room_id` is optional and may name a deleted room. Columns, in order: `booking_id`, `room`, `slot_start`, `slot_end`, `email`, `status`, `created_at`, `cancelled_at`; instants are RFC 3339 in the system zone; `cancelled_at` is empty for a confirmed booking. Rows are ordered by slot start, then booking id, and streamed. Any cell starting with `=`, `+`, `-`, `@`, a tab, or a carriage return is prefixed with a single quote. The response is `text/csv; charset=utf-8` with an attachment filename.

**Repository.** Git on `main`, every commit signed, no remote and no push. `bin/` and database files are in `.gitignore`. `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md` are listed in `.git/info/exclude`. No docker command is run.

**Tests.** Every behavior test builds the program with `app.Build` on a SQLite file in `t.TempDir()`, migrated by the real migrations, with a controllable clock. Graceful shutdown is tested by sending an interrupt to the built binary; SIGTERM is registered on the same path. The run before each report includes `-race`.
