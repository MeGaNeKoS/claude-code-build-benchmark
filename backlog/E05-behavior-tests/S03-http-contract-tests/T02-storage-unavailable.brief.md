# Brief: E05/S03/T02 Storage unavailable tests

Read this whole file and the ticket beside it.

## Must

1. Storage unavailable tests, in `tests/rest/test_storage_unavailable_negative.py`, as listed under Tests.
2. `.venv/Scripts/python -m unittest discover -s tests -t .` runs the whole suite in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
3. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/rest/` and may extend `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/support/` gains a way for a test to know the running service's database file path and to hold a write lock on it from a separate `sqlite3` connection (`BEGIN IMMEDIATE`), released on every exit. That connection is the outside party competing for the file; it reads nothing and writes nothing.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: `POST /tickets` and `POST /accounts` on the running service.
- **Reuse**: `tests/support/`, the shared calls in `tests/tickets/`.

Facts read in the code: write transactions start with `BEGIN IMMEDIATE`, the busy timeout is 5 seconds, and SQLite busy, locked, and I/O failures answer 503 `storage_unavailable`. The ticket service closes ended windows inside every unit of work, so reads also take the write lock.

## Tests

1. Storage unavailable (negative)
   - `Test:` rows: a customer's `POST /tickets`, and `POST /accounts` for a new email, each sent while the lock is held. Each answers 503 `storage_unavailable` as `application/problem+json`, no sooner than 5 seconds and within a 30 second test limit. Then release the lock: the customer's `GET /tickets` lists no ticket, the same `POST /accounts` answers 201 (the email was not taken), and the same `POST /tickets` answers 201.
     `Missing:` without the mapping, the answer is 500 `internal_error`; with a partial write kept, the list holds a ticket or the sign up answers 409.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
