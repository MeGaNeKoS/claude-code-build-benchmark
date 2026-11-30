# Brief: E05/S02/T01 Open, view, and list tests

Read this whole file and the ticket beside it.

## Must

1. Open and view positive tests, in `tests/tickets/test_open_and_view_positive.py`, and negative tests, in `tests/tickets/test_open_and_view_negative.py`, as listed under Tests.
2. Ticket list positive tests, in `tests/tickets/test_ticket_list_positive.py`, and negative tests, in `tests/tickets/test_ticket_list_negative.py`, as listed under Tests.
3. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
4. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds `tests/tickets/` (a package) and may extend `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... every rule, every refusal with its reason, every state a ticket moves through ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/tickets/` owns the ticket behavior tests and the ticket calls they share (open, get, list, and, for later tasks, take, resolve, reopen, comment). Signing up and signing in are now needed by two parts, so `sign_up` and `sign_in` from `tests/accounts/accounts_calls.py` move to `tests/support/`, with a helper that signs up and signs in a new customer and one that signs in the seeded agent (`AGENT_EMAIL`, `AGENT_PASSWORD` in `tests/support/service.py`); the accounts tests import them from there.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: `POST /tickets`, `GET /tickets/{id}`, `GET /tickets` on the running service.
- **Reuse**: `ServiceTestCase` (`tests/support/case.py`), `Client`, `Call`, `Reply` (`tests/support/client.py`), `StandInClock` (`tests/support/clock.py`).

Facts read in the code: title 1 to 200, description 1 to 10000 characters after trimming surrounding whitespace (`ticketdesk/services/tickets/tickets.py`); a field error is 400 `request_invalid` with an `errors` entry whose `field` is `body.title` or `body.description`; `limit` is 1 to 100, default 50, `cursor` at least 1 (`ticketdesk/server/rest/pagination.py`); a customer sees only tickets whose `owner_id` is theirs, the agent sees all (`ticketdesk/services/tickets/access.py`); the list answer is `{"tickets": [...], "next_cursor": int | null}`.

## Tests

1. Open and view
   - `Test:` positive: a customer opens a ticket with title and description padded by spaces. Observe 201 with an integer `id`, `owner_id` equal to the customer's account `id`, `assignee_id`, `resolved_at`, `closed_at` null, `status` `open`, trimmed title and description, `created_at` and `updated_at` equal to the stand in clock in whole seconds with `Z`; the opener's and the agent's `GET /tickets/{id}` each return a body equal to the 201 body.
     `Missing:` without storing, GET answers 404; without trimming, the title keeps its spaces.
   - `Test:` positive rows: a title of exactly 200 characters and a description of exactly 10000 characters (after trimming) each answer 201.
     `Missing:` an off by one limit refuses a row.
   - `Test:` negative rows on `POST /tickets` by a customer: empty title, title of only spaces, title of 201 characters, empty description, description of only spaces, description of 10001 characters, title missing, description missing, title as a number. Each answers 400 `request_invalid` with an `errors` entry naming the field; after the rows, the customer's `GET /tickets` lists no ticket.
     `Missing:` without the check, the row answers 201 and the list is not empty.
   - `Test:` negative: the agent's `POST /tickets` answers 403 `permission_required`, and the agent's `GET /tickets` lists nothing.
     `Missing:` without the rule, 201 and a listed ticket.
   - `Test:` negative: customer B's `GET /tickets/{id}` on customer A's ticket and anyone's `GET /tickets/{id}` on an id that does not exist both answer 404 `not_found`, with bodies equal once `request_id` and `instance` are removed.
     `Missing:` without the visibility rule, B gets 200; with a different refusal for hidden tickets, the bodies differ.
2. List
   - `Test:` positive: customers A and B open tickets, interleaved, with the clock moved between them. A's list holds exactly A's tickets, B's exactly B's, the agent's every ticket; each list is newest first (ids descending).
     `Missing:` without the owner filter, A sees B's tickets; with another order, the ids are not descending.
   - `Test:` positive: with five tickets, pages of `limit` 2 following `next_cursor` return all five ids exactly once in order, and the last page's `next_cursor` is null. With 51 tickets and no `limit`, the first page holds 50 and a non null `next_cursor`, and the next page holds the one left.
     `Missing:` with a wrong cursor comparison, an id repeats or is skipped; without the null, paging never ends; without the default, the first page holds 51.
   - `Test:` negative rows on `GET /tickets`: `limit` 0, `limit` 101, `limit` `abc`, `cursor` 0 each answer 400 `request_invalid` with an `errors` entry naming the query field.
     `Missing:` without bounds, the row answers 200.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
