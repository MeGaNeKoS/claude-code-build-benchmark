---
status: done
owner: service
---

# T01 Project and startup

## Done when

- `git init` has made a repository on branch `main`; `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md`; `.gitignore` covers the venv, caches, and database files; `ARCHITECTURE.md` exists at the root with the approved content of `backlog/ARCHITECTURE.draft.md`.
- `.venv` is built from `C:\Users\MeGaNeKo\AppData\Local\Programs\Python\Python311\python.exe`; `pyproject.toml` pins every dependency to an exact version and they install and import together in the venv.
- `ruff check` and `mypy --strict` pass on the package.
- `python -m ticketdesk` with the three required variables set listens on `TICKETDESK_HOST:TICKETDESK_PORT`, creates the SQLite file at `TICKETDESK_DATABASE_PATH` in WAL mode, and runs the migration runner (no tables yet).
- Each required variable missing, and `TICKETDESK_PORT=abc`, exits nonzero with a message naming the variable.
- `GET /nope` answers 404 `not_found` and a wrong method on a route that exists answers 405 `method_not_allowed` (no product route exists yet, so a scratch route shows it), both `application/problem+json` with `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors: []`.
- A request carrying `X-Request-ID: abc-123` gets it back in the header and the problem body; one carrying an invalid value or none gets a fresh UUID4.
- A POST with `Content-Length` over 65536 is answered 413 `payload_too_large` without the body being read; a chunked body that grows past 65536 bytes is cut off with the same answer.
- One JSON access log line per request with method, route, status, duration, and request id.
- An interrupt while a request is in flight lets it finish, and the process exits within 10 seconds.
- The work is one signed commit on `main`, shown by `git log --show-signature`; nothing is pushed.

## Context

No docker command is ever run here. Nothing is pushed. No test is written.
