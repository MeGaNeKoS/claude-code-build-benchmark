# Brief: E01/S01/T01 Project and startup

Read this whole file, then `backlog/ARCHITECTURE.draft.md` in full. The draft is the approved architecture document.

## Must

1. `git init -b main` makes the repository at `F:\Programming\python\ticket-desk-check`. Before the first commit, `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md`; none of them appears in `.gitignore`. `.gitignore` covers `.venv/`, `__pycache__/`, the SQLite files (`*.db`, `*.db-wal`, `*.db-shm`), and `scratch/`.
2. `ARCHITECTURE.md` at the root has exactly the content of `backlog/ARCHITECTURE.draft.md`.
3. `.venv` is built from `C:\Users\MeGaNeKo\AppData\Local\Programs\Python\Python311\python.exe`. `pyproject.toml` names the package `ticketdesk`, requires Python 3.11, and pins every runtime dependency (fastapi, uvicorn, pydantic, pydantic-settings, email-validator) and dev tool (ruff, mypy) to an exact version; all install into the venv and import together. Report the pinned versions.
4. `ruff check .` and `mypy --strict ticketdesk` pass from the venv.
5. `python -m ticketdesk` with `TICKETDESK_DATABASE_PATH`, `TICKETDESK_AGENT_EMAIL`, `TICKETDESK_AGENT_PASSWORD` set listens on `TICKETDESK_HOST:TICKETDESK_PORT` (defaults `127.0.0.1:8000`), creates the SQLite file at the database path in WAL journal mode, and runs the migration runner. With no migration files, `PRAGMA user_version` stays 0 and startup succeeds.
6. Each of the three required variables missing, `TICKETDESK_PORT=abc`, `TICKETDESK_PORT=0`, `TICKETDESK_LOG_LEVEL=LOUD`, and a database path whose parent folder does not exist each exit nonzero with a message on stderr naming the variable; no traceback is printed.
7. `GET /nope` answers 404 `not_found`; `DELETE /tickets` (no route) answers 404 too, and a wrong method on a route that exists answers 405 `method_not_allowed`, shown with a scratch route. Every error is `Content-Type: application/problem+json` with `type` (`urn:ticketdesk:problem:<code with - for _>`), `title`, `status` equal to the status line, `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, and `errors` always an array. A 401 response carries `WWW-Authenticate: Bearer` (no 401 is reachable yet; the formatter does it).
8. A request whose `X-Request-ID` is 1 to 64 characters of letters, digits, and `-` gets that value back in the `X-Request-ID` response header and, on an error, in `request_id`. A missing, empty, 65 character, or otherwise invalid value gets a fresh UUID4 instead. Every response, success or error, carries the header.
9. A request declaring `Content-Length` over 65536 is answered 413 `payload_too_large` before its body is read. A chunked body that grows past 65536 bytes is answered 413 `payload_too_large` once the limit is crossed. A `Content-Length` that is not a non-negative integer is refused with 400 by uvicorn before the app runs, and the next request is served normally; the app holds no check of its own for it, since none is reachable.
10. A request body that fails route validation (shown with a scratch route taking a JSON model) answers 400 `request_invalid` with one `errors` entry per failing field, each `{"field", "code", "detail"}`. A body that is not JSON answers the same way.
11. An exception escaping a route (shown with a scratch route that raises) is logged with its traceback and request id, and answered 500 `internal_error` with no cause in the body; the next request is served normally.
12. Logs are JSON lines on stdout, with time, level, logger, message, and fields. One access line per request carries method, route template (the raw path, cut to 200 characters, when no route matched), status, duration in milliseconds, and request id. No body, header value other than the request id, token, or password is logged.
13. Uvicorn trusts `X-Forwarded-*` only from `TICKETDESK_FORWARDED_ALLOW_IPS` (default `127.0.0.1`).
14. On an interrupt with a request in flight (shown with a scratch route that waits 3 seconds), that request finishes with its response, and the process exits within 10 seconds of the interrupt.
15. The work is one signed commit on `main` with a Conventional Commit subject, shown by `git log --show-signature`. Nothing is pushed.
16. Scratch routes and scripts live in `scratch/` and are deleted before the commit.
17. `.gitignore` also covers `*.egg-info/`, and `git status --short` is empty after the work. Changes made after commit `ab6a9bf` go in one more signed commit on top of it; `ab6a9bf` is not amended.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/`. You do no work beyond this brief.

Quoted from the user: "Use the Python installed here. Never run a docker command here. Git: init on main, signed commits, no push." The git signing key and gpg program are already set in git config; signing works from this shell.

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: as the architecture document's Modules table. This task creates `ticketdesk/__main__.py` (entry), `ticketdesk/composition.py`, `ticketdesk/server/rest/`, `ticketdesk/infrastructure/config/`, `ticketdesk/infrastructure/database/`, `ticketdesk/pkg/clock/`, `ticketdesk/pkg/logging/`, and an empty `migrations/`. `services/`, `repositories/`, and `infrastructure/passwords/` are not created yet.
- **Dependency**: only the edges the architecture document lists. In this task: entry -> composition, config, logging; composition -> rest, config, database, clock, logging; database -> logging; config -> logging; rest -> logging. rest never imports config, database, or uvicorn.
- **Boundary**: environment to `Config` in config; HTTP headers (request id, content length) and framework errors to problem responses in rest.
- **Seam**: the process started by `python -m ticketdesk`, and HTTP requests to it.
- **Reuse**: no project code exists. Library facilities: pydantic-settings for reading environment variables with the `TICKETDESK_` prefix; FastAPI exception handlers for `RequestValidationError`, Starlette's `HTTPException`, and `Exception`; uvicorn for serving, proxy header trust, and graceful shutdown timeout; stdlib `sqlite3`, `logging`, `uuid`. The problem error classes follow the `api` skill reference `references/problem-json/python.md`.

### Function plan

Top function, `ticketdesk/__main__.py`:

```python
def main() -> int:
    try:
        config = load_config()
    except ConfigError as error:
        return report_config_error(error)   # prints to stderr, returns 2
    configure_logging(config.log_level)
    try:
        app = build_app(config, SystemClock())
    except StartupError as error:
        return report_startup_error(error)  # writes the message to stderr, logs it, returns 1
    serve(app, config)
    return 0
```

Signatures, in the order to fill them:

- `infrastructure/config`: `load_config() -> Config`. `Config` is frozen and holds `database_path: Path`, `agent_email: str`, `agent_password: str` (never in a repr or log), `host: str`, `port: int` (1 to 65535), `forwarded_allow_ips: str`, `log_level` (one of `DEBUG`, `INFO`, `WARNING`, `ERROR`). Raises `ConfigError` carrying the variable names at fault and a message naming each.
- `pkg/logging`: `configure_logging(level: str) -> None`. JSON line formatter on stdout; extra fields passed to a log call appear as keys.
- `pkg/clock`: `class Clock(Protocol): def now(self) -> datetime` returning an aware UTC time; `class SystemClock`.
- `composition`: `StartupError(Exception)` is defined here, carrying a message for the operator; composition owns startup. `build_app(config: Config, clock: Clock) -> FastAPI`: `open_database(config.database_path)`, `apply_migrations(database, MIGRATIONS_DIR)`, `create_rest_app()`. It turns `DatabaseOpenError` and `MigrationError` from database into `StartupError` with their message, chained with `from`. `__main__` imports `StartupError` from composition; entry never imports database. `clock` is unused in this task and stays a parameter. `MIGRATIONS_DIR` is the repository's `migrations/` folder, committed with a `migrations/.gitkeep`; a missing folder is a `MigrationError`.
- `infrastructure/database`: `DatabaseOpenError` and `MigrationError`, both plain `Exception` subclasses carrying a message. `open_database(path: Path) -> Database` checks the parent folder exists (else raises `DatabaseOpenError` naming `TICKETDESK_DATABASE_PATH`), creates the file, sets WAL. `Database.connect()` is a context manager yielding a `sqlite3.Connection` with foreign keys on and a 5 second busy timeout, closed on every exit. `apply_migrations(database: Database, migrations_dir: Path) -> None` applies, in number order, each `NNNN_<name>.up.sql` whose number is above `PRAGMA user_version`, each in one transaction that also sets `user_version` to its number; a failing file rolls back and raises `MigrationError` naming the file. Files named `NNNN_<name>.down.sql` are never applied.
- `server/rest`: `create_rest_app() -> FastAPI` registers the request id, body size limit, and access log handling and the exception handlers. The problem module holds the categories as classes (`request_invalid` 400, `authorization_required` 401, `authorization_invalid` 401, `invalid_credentials` 401, `permission_required` 403, `not_found` 404, `method_not_allowed` 405, `email_taken` 409, `ticket_not_open` 409, `ticket_not_in_progress` 409, `ticket_not_resolved` 409, `ticket_closed` 409, `payload_too_large` 413, `rate_limited` 429, `internal_error` 500, `server_busy` 503, `storage_unavailable` 503), one mapping function from a framework error to a category, and one `problem_response(error: Exception, request_id: str)` that alone builds error responses. Categories no route uses yet are still defined, so later tasks only add mappings.
- `__main__`: `serve(app: FastAPI, config: Config) -> None` runs uvicorn on host and port, with proxy headers trusted from `forwarded_allow_ips`, a 10 second graceful shutdown, and uvicorn's own access log off (rest writes the access line).

## Report

For each Must by number: what you ran and what came back (the command or request and its output, trimmed to what shows the result). Name the function that handles each of Musts 9, 11, 12, 14. List the pinned versions. List every file in the commit. Report the commit hash and the `git log --show-signature` output.
