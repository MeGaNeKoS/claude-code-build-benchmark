# Architecture

Room booking service: an HTTP JSON API over one SQLite database file, run as one instance behind a TLS proxy. Execution starts in `cmd/roombooking`, which loads the config, calls `app.Build`, serves HTTP, and shuts down gracefully on an interrupt or SIGTERM. Behavior tests live in `tests/<part>/` and start the program through `app.Build` with a temporary database file and a stand-in clock.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| cmd | `cmd/roombooking/` | process start, signal handling, graceful shutdown |
| app | `app/` | building the program once from a config and a clock |
| rest | `server/rest/` | routes, bearer token extraction, request decoding, JSON and CSV encoding, the one problem+json error mapper, request logs, panic recovery, request limits, health and readiness |
| accounts | `services/accounts/` | accounts, roles, password rules and hashing, sessions and tokens, the sign in failure limit, the admin account from config |
| scheduling | `services/scheduling/` | rooms, opening hours, the slot grid in the system time zone, bookings, waitlist entries, promotion, the day view, export rows, and every refusal reason for them |
| accounts store | `repositories/accounts/` | SQL and row mapping for accounts, sessions, sign in failures |
| scheduling store | `repositories/scheduling/` | SQL and row mapping for rooms, opening hours, bookings, waitlist entries; the write transaction each scheduling use case runs in |
| config | `infrastructure/config/` | reading and checking environment config |
| sqlite | `infrastructure/sqlite/` | opening the database with its pragmas, running migrations |
| migrations | `migrations/` | SQL migration files, embedded |

## Dependencies

cmd -> app, config
app -> rest, accounts, scheduling, accounts store, scheduling store, config, sqlite
rest -> accounts, scheduling
scheduling -> accounts
accounts store -> accounts
scheduling store -> scheduling
sqlite -> migrations

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| Environment | variables | `config.Config` | config |
| HTTP request | JSON body, path and query values | scheduling and accounts input types, through their constructors | rest |
| HTTP request | `Authorization: Bearer` token | the signed in account | rest extracts, accounts verifies |
| Local wall time | a date, a weekday hour, an RFC 3339 slot start | a UTC instant on the slot grid | scheduling |
| Database row | the stored row | accounts and scheduling types | each store |
| HTTP response | product results and errors | JSON, problem+json, CSV | rest |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| SQLite driver | `modernc.org/sqlite` through `database/sql` | sqlite, accounts store, scheduling store |
| Migrations | `github.com/pressly/goose/v3` | sqlite |
| HTTP routing | `net/http` `ServeMux` | rest |
| Logging | `log/slog`, JSON to stdout | rest, cmd, app |
| CSV | `encoding/csv` | rest |
| Password hashing | `crypto/pbkdf2` with SHA-256 | accounts |
| Tokens | `crypto/rand`, `crypto/sha256` | accounts |
| Time zones | `time`, with `time/tzdata` embedded | scheduling, config |
| Lint | `golangci-lint`, built with go1.26.11 into `bin/` | development |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Go --kinds-Go=fsitacv --exclude='*_test.go' <module path>
```

## Decisions

Toolchain and repository
- `go.mod` says `go 1.26` and `toolchain go1.26.11`. Lint runs `bin/golangci-lint`, built with go1.26.11; the copy in `~/go/bin` is never used or changed. `bin/` and database files are in `.gitignore`. Git branch `main`, every commit signed, nothing pushed. No docker command is run on this machine.

Runtime
- Config is read from environment variables: `ROOMBOOKING_ADDR` (default `127.0.0.1:8080`), `ROOMBOOKING_DB_PATH` (required), `ROOMBOOKING_TIMEZONE` (required, an IANA name), `ROOMBOOKING_ADMIN_EMAIL` and `ROOMBOOKING_ADMIN_PASSWORD` (both required). A missing or invalid value stops startup with a message naming it.
- SQLite runs in WAL mode with foreign keys on, a 5 second busy timeout, and one open connection, so every write transaction runs alone. Migrations run at startup.
- HTTP limits: headers read within 5 s, the whole request within 10 s, the response written within 30 s, idle connections closed after 60 s, headers at most 16 KiB, bodies at most 16 KiB. On an interrupt or SIGTERM, requests in flight get 15 s to finish.
- A request log line holds method, path without query, status, duration, and response size. Bodies, tokens, and passwords are never logged. A panic in a handler is logged and answered with a 500 problem.
- `GET /healthz` answers 200 while the process runs. `GET /readyz` answers 200 when the database answers a ping, 503 otherwise. Neither needs a token.

Errors
- Every refusal is RFC 9457 problem+json with a stable `code` and a `detail` sentence. Malformed input is 400, a missing or bad token 401, a non admin on an admin route 403, an unknown or not owned record 404, a refusal because of current state 409, input that breaks a rule 422, an oversized body 413, a locked sign in 429 with `Retry-After`.
- A booking or waitlist entry owned by someone else answers 404, the same as one that does not exist.

Accounts
- An email is a bare address that `net/mail` parses, at most 254 bytes, stored lowercased. Signing up with a taken email is refused with `email_taken`.
- A password is 12 to 128 characters, counted as Unicode code points. Hashes use PBKDF2 SHA-256, 600,000 iterations, a 16 byte random salt, a 32 byte key, stored with their parameters. At most as many hashes run at once as the machine has CPUs; the rest wait.
- A token is 32 random bytes, base64url encoded, sent as `Authorization: Bearer`. Only its SHA-256 hash is stored. It lasts 24 hours from sign in and does not extend. Sign out ends that one token.
- Sign in for an unknown email takes the same time and gives the same answer as a wrong password. While an email has 5 failures in the last 15 minutes, sign in for it is refused without checking the password, and a refused attempt is not counted as a failure. A successful sign in clears that email's failures.
- The admin account from config is created at startup if no account has that email; an existing account with that email is made admin and its password is left alone. The admin can also book like anyone else. There is one admin role; every other account is a person.

Rooms
- A room has a name (1 to 100 characters, unique among rooms not deleted), a capacity (1 to 1000 seats), and opening hours per weekday: closed, or an opening hour and a closing hour, whole hours from 0 to 24, opening before closing.
- Only the admin creates, edits, and deletes rooms. Anyone signed in lists and reads rooms not deleted.
- An edit replaces name, capacity, and hours together. It is refused with `room_change_strands_bookings`, listing the affected slots, when a confirmed booking in a slot not yet started would fall outside the new hours, or a slot not yet started would hold more confirmed bookings than the new capacity. A capacity raise promotes waitlist entries into the new seats, in the same transaction.
- Delete is soft: the room stops being listed and bookable, its bookings stay in the export. It is refused with `room_has_future_bookings` while any confirmed booking is in a slot not yet started.

Slots and time
- One time zone, from config, for the whole system. A slot is one hour of real time starting on a local wall clock hour. A day's slots in a room are the hours whose local start hour is at least the opening hour and less than the closing hour for that weekday. On a day when clocks go forward, the skipped hour has no slot. On a day when clocks go back, the repeated hour gives two slots.
- A slot start is sent and returned as RFC 3339 with its offset, which tells the two repeated hours apart. A start that is not on a local hour is refused.
- "At most 30 days ahead" means the slot's local date is no later than today's local date plus 30 days. A slot that has started is refused.
- Instants are stored as UTC Unix seconds.

Bookings
- A booking is `confirmed` or `cancelled`. A slot holds at most capacity confirmed bookings. A person holds at most one confirmed booking per slot start, across all rooms, enforced by a unique index.
- Booking a full slot is refused with `slot_full`, and the detail says the waitlist is open.
- Cancel sets `cancelled` and the cancel time. Only the owner cancels, and only before the slot starts. A cancelled booking cannot be cancelled again or rescheduled.
- Reschedule moves the booking in place: it keeps its id and created time and takes the new room and slot. It passes the same checks as a new booking, except that the booking being moved does not count against its owner's one booking per hour. Moving to the same room and slot is refused. If refused, the booking is unchanged.
- `GET /me/bookings` lists the caller's confirmed bookings whose slot has not ended, soonest first.

Waitlist
- A waitlist entry is `waiting`, `promoted`, or `skipped`. Joining is refused for a slot with a free seat, for an hour where the person holds a confirmed booking in any room, and for a room and slot where they already wait. It passes the same slot checks as a booking. A person may wait for several rooms at the same hour.
- When a seat frees (a cancel, a reschedule away, a capacity raise), the earliest waiting entry for that room and slot is promoted in the same transaction: the entry becomes `promoted` and a new confirmed booking is created for its owner, with the promotion time as its created time. An entry whose owner holds a confirmed booking for that hour becomes `skipped`, and the next one is tried.
- A waiting entry for a slot that has started is over: nothing promotes it and the list leaves it out. No job rewrites it.
- `GET /me/waitlist-entries` lists the caller's waiting entries for slots not started, without a position. There is no way to leave a waitlist.

Day view
- `GET /rooms/{room_id}/slots?date=YYYY-MM-DD` gives each slot of that local date with its start, end, capacity, and seats taken, for any date. The admin also sees the email of each confirmed booking.

Export
- `GET /admin/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD&room_id=` is admin only. `from` and `to` are local dates, both required, inclusive, at most 366 days apart; `room_id` is optional. It holds confirmed and cancelled bookings whose slot starts in the range, deleted rooms included, ordered by slot start then booking id, with a header row: booking id, room, slot start, slot end, email, status, created at, cancelled at. Times are RFC 3339 in the system zone; an empty cancelled at is an empty cell. A cell starting with `=`, `+`, `-`, `@`, tab, or carriage return is prefixed with `'`. The body streams.

Routes
- `POST /accounts`, `POST /sessions`, `DELETE /sessions/current`
- `GET /rooms`, `GET /rooms/{room_id}`, `POST /rooms`, `PUT /rooms/{room_id}`, `DELETE /rooms/{room_id}`
- `GET /rooms/{room_id}/slots`
- `POST /bookings`, `POST /bookings/{booking_id}/cancel`, `POST /bookings/{booking_id}/reschedule`, `GET /me/bookings`
- `POST /waitlist-entries`, `GET /me/waitlist-entries`
- `GET /admin/bookings.csv`
- `GET /healthz`, `GET /readyz`

Tables
- `accounts`, `sessions`, `sign_in_failures`, `rooms`, `room_hours`, `bookings`, `waitlist_entries`.
