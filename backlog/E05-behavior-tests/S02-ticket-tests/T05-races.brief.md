# Brief: E05/S02/T05 Concurrent request tests

Read this whole file and the ticket beside it.

## Must

1. Concurrent change tests, in `tests/tickets/test_concurrent_changes_positive.py` (the races where every request may succeed: comments and reads) and `tests/tickets/test_concurrent_changes_negative.py` (the races where one request must lose), as listed under Tests.
2. Every race starts its requests together through `run_together` (`tests/support/together.py`), waits under its limit, and runs at least 20 rounds on fresh tickets in one test, so both orders are reached; the test records how many rounds each order won and the report gives those counts.
3. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
4. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/tickets/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... and the races. What I need to be sure of is the behavior when the parts are connected, such as a ticket ending in the wrong state" and "Builds, lint, and tests run in the foreground. Never run a docker command here." and "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/tickets/` owns these tests.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: the change, comment, and read routes on the running service, hit at once.
- **Reuse**: `run_together`, the shared helpers in `tests/tickets/` and `tests/support/`.

Facts read in the code: every write runs in a `BEGIN IMMEDIATE` transaction with a 5 second busy timeout; a status change is stored only where the stored status is still the one it started from; the service has one agent, so "two agents" is the one agent sending two requests.

## Tests

1. Must lose (`negative`), each round asserting the answers and then the ticket as `GET /tickets/{id}` reads it:
   - `Test:` two takes of an open ticket: one 200 and one 409 `ticket_not_open`; the ticket reads `in_progress` with `assignee_id` set and `updated_at` equal to the 200 body's.
     `Missing:` without the guarded write, both answer 200.
   - `Test:` two resolves of an in progress ticket: one 200 and one 409 `ticket_not_in_progress`; the ticket reads `resolved` with `resolved_at` equal to the 200 body's.
     `Missing:` without the guard, both answer 200.
   - `Test:` two reopens by the opener of a resolved ticket: one 200 and one 409 `ticket_not_resolved`; the ticket reads `open` with `assignee_id` and `resolved_at` null.
     `Missing:` without the guard, both answer 200.
   - `Test:` the opener's reopen and the agent's take of a resolved ticket: the only allowed outcomes are reopen 200 with take 409 `ticket_not_open` and the ticket `open`; or reopen 200 then take 200 and the ticket `in_progress` with the agent assigned and `resolved_at` null. Any other pair, or a final state that does not match the pair, fails.
     `Missing:` a take that ignores the stored status gives take 200 with reopen 200 and a final state carrying `resolved_at`.
2. All succeed (`positive`):
   - `Test:` twenty comments on one ticket at once, ten by the opener and ten by the agent, each with a distinct body: all 201 with distinct ids; the comment list (limit 100) holds exactly those twenty bodies, ids ascending; the ticket reads as before.
     `Missing:` a lost write leaves fewer than twenty; a failed transaction answers 503 or 500.
   - `Test:` ten reads at once of a resolved ticket with the clock at its window's end, five `GET /tickets/{id}` and five `GET /tickets` by opener and agent: all 200, every one shows `closed` with `closed_at` equal to `resolved_at` + 7 days; then a comment answers 409 `ticket_closed`.
     `Missing:` two requests closing the same ticket at once, without the guard and the write lock, answer 500 or show different `closed_at` values.

## Report

For each Must by number: what you ran and what came back, with the order counts per race. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
