# Brief: E05/S02/T04 Seven day window tests

Read this whole file and the ticket beside it.

## Must

1. Reopen window positive tests, in `tests/tickets/test_reopen_window_positive.py`, and negative tests, in `tests/tickets/test_reopen_window_negative.py`, as listed under Tests.
2. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
3. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/tickets/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes." and "Test the service the way a caller uses it, through the HTTP API with the real database ... the 7 day rule ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/tickets/` owns these tests.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: `GET /tickets/{id}`, `GET /tickets`, `GET /tickets/{id}/comments`, and the change and comment routes.
- **Reuse**: the shared helpers in `tests/tickets/` and `tests/support/`.

Facts read in the code: the window ends at exactly `resolved_at` + 7 days (604800 seconds); a ticket is closed at that instant and after, by the service before any ticket read or write, with `closed_at` = `resolved_at` + 7 days; a refused write rolls back that close, so the stored row may still read `resolved` until a read, which the API never shows. A token lives 24 hours, so after moving the clock a day or more, sign in again; tokens are not part of this behavior.

## Tests

1. Reopen window
   - `Test:` positive: resolve a ticket, move the clock to `resolved_at` + 7 days minus 1 second; the opener's and the agent's `GET /tickets/{id}` and `GET /tickets` show `resolved` with `closed_at` null; then the opener's reopen answers 200 with `status` `open`.
     `Missing:` with the window ending a second early, or `<=` in place of `<`, the reads show `closed` and the reopen answers 409.
   - `Test:` positive rows at exactly `resolved_at` + 7 days, and at `resolved_at` + 30 days, with no request since the resolve: the first request is a read, by the opener and in another row by the agent, and `GET /tickets/{id}` and `GET /tickets` both show `closed` with `closed_at` equal to `resolved_at` + 7 days (not the request time).
     `Missing:` without closing before reads, they show `resolved`; with `closed_at` taken from the clock, the 30 day row shows the wrong `closed_at`.
   - `Test:` positive: resolve (R1), reopen 3 days later, take, resolve again (R2) 2 days after that; at R1 + 7 days the ticket still reads `resolved`; at R2 + 7 days it reads `closed` with `closed_at` R2 + 7 days.
     `Missing:` a window counted from the first resolve closes it at R1 + 7 days.
2. Closed refusals
   - `Test:` negative rows at exactly `resolved_at` + 7 days, each with no read first, so the write is the first request after the window: the opener's reopen, the opener's comment, the agent's take, the agent's resolve, the agent's comment. Each answers 409 `ticket_closed`; then `GET /tickets/{id}` reads `closed` with every other field as before the window, and `GET /tickets/{id}/comments` holds exactly the comments made before.
     `Missing:` without closing before writes, reopen answers 200 and comments answer 201; with a closed ticket accepted by any route, the read after differs.
   - `Test:` negative: the same five writes again after a read has stored `closed`, at `resolved_at` + 8 days; each answers 409 `ticket_closed` and nothing changes.
     `Missing:` without the closed refusal on a stored closed ticket, a write succeeds.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
