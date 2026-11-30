# Brief: E05/S02/T03 Status change tests

Read this whole file and the ticket beside it.

## Must

1. Status change positive tests, in `tests/tickets/test_status_changes_positive.py`, and negative tests, in `tests/tickets/test_status_changes_negative.py`, as listed under Tests.
2. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
3. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/tickets/` and may extend the shared ticket calls there; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason, every state a ticket moves through ... such as a ticket ending in the wrong state, so write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/tickets/` owns these tests; a reopen call joins the shared ticket calls.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: `POST /tickets/{id}/take`, `/resolve`, `/reopen`, and `GET /tickets/{id}`.
- **Reuse**: the shared helpers in `tests/tickets/` and `tests/support/`.

Facts read in `ticketdesk/services/tickets/lifecycle.py`: take needs an agent (else 403) and `open` (else `ticket_not_open`), sets `in_progress`, `assignee_id` the agent, `updated_at` now; resolve needs an agent (else 403), `in_progress` (else `ticket_not_in_progress`), and the assignee (else 403), sets `resolved`, `resolved_at` and `updated_at` now; reopen needs a customer (else 403), `resolved` (else `ticket_not_resolved`), the opener (else 403, but a non opener customer gets 404 first because they cannot see it), and now < `resolved_at` + 7 days, and sets `open`, `assignee_id` and `resolved_at` null, `updated_at` now; when the window ends the ticket becomes `closed` with `closed_at` and `updated_at` equal to `resolved_at` + 7 days. Each 409 detail reads `ticket is <current status>; <what the action needs>`. The role check comes before the status check, so a customer's take of a resolved ticket is 403.

## Tests

1. Status changes
   - `Test:` positive walk on one ticket, moving the clock a few minutes before each step: take, resolve, reopen, take, resolve, then move the clock to the second `resolved_at` + 7 days. After each step, the change's response body equals the opener's `GET /tickets/{id}` right after it, and the fields are exactly: after take, `in_progress`, `assignee_id` the agent's account id (no route returns it directly; it is non null, differs from `owner_id`, and is the same after both takes), `resolved_at` null, `updated_at` the step's time; after resolve, `resolved`, the same assignee, `resolved_at` and `updated_at` the step's time; after reopen, `open`, `assignee_id` null, `resolved_at` null, `updated_at` the step's time; at the end, `closed`, `closed_at` and `updated_at` equal to the second `resolved_at` + 7 days, `assignee_id` still the agent. `owner_id`, `title`, `description`, `created_at` never change.
     `Missing:` a transition that leaves a field unchanged, or a response computed apart from the stored row, makes a step's fields or its equality with the read differ.
   - `Test:` negative rows, each starting from a fresh ticket put in the stated status, each asserting the status, `code`, and that `GET /tickets/{id}` reads the same before and after; the 409 rows also assert that `detail` contains `ticket is <current status>`. A 403 `permission_required` detail is the fixed text and names no status, so the 403 rows assert no detail text:
     take on `in_progress`, take on `resolved`: 409 `ticket_not_open`;
     resolve on `open`, resolve on `resolved`: 409 `ticket_not_in_progress`;
     reopen on `open`, reopen on `in_progress`: 409 `ticket_not_resolved`;
     the opener's take on `open` and resolve on `in_progress`, and the agent's reopen on `resolved`: 403 `permission_required`;
     customer B's take, resolve, and reopen on A's ticket in each one's own allowed status: 404 `not_found`;
     the agent's take, resolve, and the opener's reopen on an id that does not exist: 404 `not_found`.
     `Missing:` without the guard, the row answers 200 and the read after differs; with the wrong refusal, the code differs; without the current status in a 409 detail, the detail check fails.

The service has one agent, so resolve by an agent other than the assignee has no caller and is not tested. The closed refusals are E05/S02/T04.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
