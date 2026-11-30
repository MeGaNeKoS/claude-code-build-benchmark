# Architecture

Ticket desk: a JSON over HTTP API for support tickets, backed by one SQLite file, run as one instance behind a reverse proxy that terminates TLS. Execution starts in `ticketdesk/__main__.py` (`python -m ticketdesk`), which loads the configuration, calls `build_app` in `ticketdesk/composition.py`, and serves the app with uvicorn. `build_app` takes the configuration and a clock, applies migrations, seeds the agent account, and returns the ASGI app; it is the one function that wires everything.

## Modules

| Module | Path | Owns |
| --- | --- | --- |
| entry | `ticketdesk/__main__.py` | process start: load config, set up logging, build the app, run uvicorn, graceful shutdown |
| composition | `ticketdesk/composition.py` | `build_app(config, clock)`: construction and wiring of every store, service, and the REST app, once |
| rest | `ticketdesk/server/rest/` | routes, request and response shapes, bearer token extraction, request id, body size limit, product error to problem mapping, the one problem+json formatter, access log |
| accounts | `ticketdesk/services/accounts/` | users, roles, email and password rules, sign up, sign in, token issue and check, sign in failure bound, agent seeding; ports for its stores and the password hasher |
| tickets | `ticketdesk/services/tickets/` | tickets, comments, the status type and the one transition function, who may do what, the 7 day reopen window, closing; port for its store |
| accounts store | `ticketdesk/repositories/accounts/` | SQL and row mapping for users and sessions |
| tickets store | `ticketdesk/repositories/tickets/` | SQL and row mapping for tickets and comments |
| config | `ticketdesk/infrastructure/config/` | reading and validating environment configuration |
| database | `ticketdesk/infrastructure/database/` | SQLite connection settings, transactions, the migration runner |
| passwords | `ticketdesk/infrastructure/passwords/` | scrypt hashing and verification, the bound on concurrent hashes |
| clock | `ticketdesk/pkg/clock/` | the `Clock` protocol and the system clock |
| logging | `ticketdesk/pkg/logging/` | JSON line log setup |
| migrations | `migrations/` | numbered SQL files, each with an up and a down file; no Python |

## Dependencies

entry -> composition, config, logging
composition -> rest, accounts, tickets, accounts store, tickets store, config, database, passwords, clock, logging
rest -> accounts, tickets, logging
tickets -> accounts, clock
accounts -> clock
accounts store -> accounts, database
tickets store -> tickets, database
passwords -> accounts
database -> logging
config -> logging

## Boundaries

| Where | From | To | Converted by |
| --- | --- | --- | --- |
| HTTP request | JSON body, path and query values | accounts and tickets input values (`EmailAddress`, `Password`, `TicketTitle`, ids) | rest |
| HTTP header | `Authorization: Bearer <token>` | `accounts.Actor` (user id and role), via the accounts token check | rest calls accounts |
| HTTP response | accounts and tickets values, product errors | JSON bodies; problem+json for every error | rest |
| Database row | stored row | `accounts` and `tickets` types, decoded and checked on read | accounts store, tickets store |
| Environment | environment variables | `Config` | config |
| Secret at rest | password, bearer token | scrypt hash, SHA-256 of the token | passwords, accounts |

## Libraries

| Concern | Library | Used by |
| --- | --- | --- |
| Interpreter | CPython 3.11.9 at `C:\Users\MeGaNeKo\AppData\Local\Programs\Python\Python311\python.exe`, with a project venv `.venv` built from it | all |
| HTTP routing and request validation | FastAPI | rest, composition |
| ASGI server | uvicorn (not installed yet, goes into the venv) | entry |
| Data validation and JSON shapes | pydantic v2 | rest |
| Email syntax | email-validator | accounts |
| Configuration from environment | pydantic-settings | config |
| SQL | stdlib `sqlite3`, no ORM | accounts store, tickets store, database |
| Password hashing | stdlib `hashlib.scrypt` | passwords |
| Tokens and request ids | stdlib `secrets`, `hashlib.sha256`, `uuid` | accounts, rest |
| Logging | stdlib `logging`, JSON lines on stdout | logging, all |
| Lint and format | ruff | dev |
| Type check | mypy, strict | dev |
| Tests | stdlib `unittest`, `urllib`, `http.client`; uvicorn serves the app `build_app` returns, inside the test process | tests |
| Packaging and pins | `pyproject.toml` with exact pinned versions | dev |

## Function Map

```bash
ctags -R -x --_xformat='%F:%n  %K  %s %N%S %t' --languages=Python --kinds-Python=fmcv --exclude='.venv' --exclude='__pycache__' <module path>
```

## Defaults

Product rules not set by the request, stated as they hold.

Accounts
- Roles are `customer` and `agent`. Sign up always creates a customer. The only agent is the one seeded from config.
- Email is checked by email-validator without a DNS lookup, then lowercased; it is unique. Password length is 12 to 128 characters, any characters.
- Sign up with an email already taken answers 409 `email_taken`. This tells a caller the address has an account; there is no email channel to confirm ownership, so it cannot be hidden.
- Sign in answers the same 401 `invalid_credentials` for an unknown email and a wrong password, and hashes a dummy password for an unknown email so both take the same time.
- Five failed sign ins for one email within 15 minutes refuse further sign ins for that email with 429 `rate_limited` until the 15 minutes pass. The counter lives in memory, which is correct for one instance and resets on restart.
- At most 4 password hashes run at once. A request that cannot start hashing within 10 seconds gets 503 `server_busy`.
- scrypt parameters: n = 2^15, r = 8, p = 1, 16 byte random salt, 64 byte key, stored as one self describing string.
- A token is 32 random bytes, URL safe base64. Only its SHA-256 is stored. It lives 24 hours from sign in, absolute. Expired sessions of a user are deleted when that user signs in.
- Agent seeding at startup, from `TICKETDESK_AGENT_EMAIL` and `TICKETDESK_AGENT_PASSWORD`: absent account is created as agent; an existing agent gets the configured password, so config is the source of truth; an existing customer with that email stops startup with an error naming the conflict.

Tickets
- Only a customer opens a ticket. Title 1 to 200 characters, description 1 to 10000, comment 1 to 5000, each after trimming surrounding whitespace.
- A customer sees and acts only on tickets they opened; any other ticket is 404 `not_found` to them, so its existence is hidden. An agent sees every ticket.
- Statuses: `open`, `in_progress`, `resolved`, `closed`. One transition function owns every change:

| From | Event | By | To |
| --- | --- | --- | --- |
| open | take | any agent | in_progress, assignee set to that agent |
| in_progress | resolve | the assigned agent | resolved, `resolved_at` set |
| resolved | reopen | the customer who opened it, while now < `resolved_at` + 7 days | open, assignee cleared, `resolved_at` cleared |
| resolved | reopen window ends | the service | closed, `closed_at` = `resolved_at` + 7 days |

- Any other event in any status is refused with 409 and a code naming the reason: `ticket_not_open`, `ticket_not_in_progress`, `ticket_not_resolved`, `ticket_closed`. The detail says the current status and what the action needs. An actor without the right for an action gets 403 `permission_required`.
- The window ends at exactly `resolved_at` + 7 days (604800 seconds); at that instant and after, the ticket is closed. Before any ticket read or write, the tickets service closes every resolved ticket whose window has ended, in the same transaction, using the request time from the clock. So every read at or after the instant shows `closed` and every write is refused, with no background job.
- Comments are allowed by the opener and by any agent on `open`, `in_progress`, and `resolved` tickets, and refused on `closed` with 409 `ticket_closed`.
- Title and description cannot be edited. A ticket cannot be deleted. Nobody closes a ticket by hand.
- Two agents taking one ticket at once: one wins; the store writes a status change only where the stored status is still the one the transition started from, and the loser gets 409 `ticket_not_open`.

HTTP
- Endpoints: `POST /accounts`, `POST /sessions`, `GET /tickets`, `POST /tickets`, `GET /tickets/{id}`, `POST /tickets/{id}/take`, `POST /tickets/{id}/resolve`, `POST /tickets/{id}/reopen`, `GET /tickets/{id}/comments`, `POST /tickets/{id}/comments`.
- Ids are SQLite integer ids. Timestamps are RFC 3339 UTC with `Z`, stored as the same text.
- Lists: `GET /tickets` newest first, `GET /tickets/{id}/comments` oldest first; `limit` 1 to 100, default 50; a keyset cursor `cursor` holding the last id seen; the response carries `next_cursor`, null on the last page.
- Errors are RFC 9457 `application/problem+json` with `type` `urn:ticketdesk:problem:<code>`, `code`, `request_id`, and `errors` (always an array). A 401 carries `WWW-Authenticate: Bearer`.
- Request id: the proxy's `X-Request-ID` when it is 1 to 64 characters of letters, digits, and `-`, else a new UUID4; echoed in the response header.
- A request body over 64 KiB is refused with 413 `payload_too_large`, by its `Content-Length` before reading, or as it streams.
- An unhandled exception is logged with its cause and answered 500 `internal_error` with no cause in the body; the server keeps serving. A SQLite busy or I/O failure is 503 `storage_unavailable`.
- One access log line per request: method, route template, status, duration, request id. Bodies, tokens, and passwords are never logged.

Runtime
- Config, all from environment: `TICKETDESK_DATABASE_PATH`, `TICKETDESK_AGENT_EMAIL`, `TICKETDESK_AGENT_PASSWORD` required; `TICKETDESK_HOST` default `127.0.0.1`, `TICKETDESK_PORT` default `8000`, `TICKETDESK_FORWARDED_ALLOW_IPS` default `127.0.0.1`, `TICKETDESK_LOG_LEVEL` default `INFO`. A missing or invalid value exits nonzero naming the variable.
- SQLite: WAL journal, foreign keys on, busy timeout 5 seconds, one connection per request, write transactions opened with `BEGIN IMMEDIATE`.
- Tables: `users`, `sessions`, `tickets`, `comments`. Migrations apply at startup in order, tracked by `PRAGMA user_version`; each has a down file, applied by hand.
- Shutdown on SIGINT or SIGTERM: requests in flight get 10 seconds to finish, then the rest are cut.
- The proxy owns TLS, HSTS, client read timeouts for slow headers and bodies, and per IP rate limits. The service trusts `X-Forwarded-*` only from `TICKETDESK_FORWARDED_ALLOW_IPS`. No CORS headers are sent.
- Git: repository on `main`, Conventional Commit messages, one signed commit per accepted task, never pushed. `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md` are listed in `.git/info/exclude`.
- Behavior tests live in `tests/<part>/` (`accounts`, `tickets`, `rest`) as `test_<area>_positive.py` and `test_<area>_negative.py`, with code only tests call in `tests/support/`. Each test builds the app with `build_app` over a fresh SQLite file and a stand in clock and drives it through HTTP; startup failures run `python -m ticketdesk` as a child process. The clock is the only stand in, and nothing below the HTTP API and the process entry is tested. Run them with `.venv/Scripts/python -m unittest discover -s tests -t .`, in the foreground.

Not built: sign out, password change or reset, more than one agent, editing or deleting tickets, filtering or searching lists, a health endpoint, CORS.
