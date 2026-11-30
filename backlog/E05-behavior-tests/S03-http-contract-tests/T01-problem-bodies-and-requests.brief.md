# Brief: E05/S03/T01 Problem body and request handling tests

Read this whole file and the ticket beside it.

## Must

1. Problem body tests, in `tests/rest/test_problem_body_positive.py`, as listed under Tests.
2. Request id tests, in `tests/rest/test_request_id_positive.py` and `tests/rest/test_request_id_negative.py`, as listed under Tests.
3. Body size tests, in `tests/rest/test_body_limit_positive.py` and `tests/rest/test_body_limit_negative.py`, as listed under Tests.
4. Routing and malformed body tests, in `tests/rest/test_routing_negative.py`, as listed under Tests.
5. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
6. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds `tests/rest/` (a package) and may extend `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... every refusal with its reason ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/rest/` owns the HTTP contract tests. A chunked request with no `Content-Length`, and a request with a raw byte body, are sent through `http.client` from `tests/support/` (the client gains this; `urllib` adds a length).
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: any route on the running service.
- **Reuse**: `tests/support/`, the shared calls in `tests/tickets/`.

Facts read in the code (`ticketdesk/server/rest/problem.py`, `request_context.py`, `body_limit.py`): a problem body holds `type` (`urn:ticketdesk:problem:` then the code with `_` written as `-`), `title`, `status`, `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, `errors`; content type `application/problem+json`; an incoming `X-Request-ID` matching `[A-Za-z0-9-]{1,64}` is kept, else a new UUID4 is made, and it is echoed in the `X-Request-ID` response header; the body limit is 65536 bytes, checked from `Content-Length` before reading and while streaming. A non integer `Content-Length` is refused by uvicorn before the app and is not tested.

## Tests

1. Problem body (positive): rows, each producing a real refusal through its route: 400 (`POST /tickets` with an empty title), 401 (`GET /tickets` with no header), 403 (agent `POST /tickets`), 404 (`GET /tickets/999999`), 405 (`PUT /tickets`), 409 (sign up an email twice), 413 (a 70000 byte body on `POST /tickets`), 429 (six wrong sign ins for one email). Each answer has content type `application/problem+json`, `status` equal to the HTTP status, `type` equal to the prefix plus its `code` with `-` for `_`, non empty `title` and `detail`, `instance` equal to `/problems/` plus `request_id`, `request_id` equal to the `X-Request-ID` header, and `errors` a list.
   `Missing:` an error not run through the one formatter has another content type or lacks fields.
2. Request id
   - `Test:` positive rows of `X-Request-ID`: `a`, 64 characters of letters, digits, and `-`. Echoed unchanged in the response header on a 200 (`GET /tickets` as a customer) and in `request_id` of a 404.
     `Missing:` without keeping the proxy's id, the header holds a UUID.
   - `Test:` negative rows: no header, 65 characters, `abc_def`, `abc def`. The response header and a 404's `request_id` hold a UUID4 (parses with `uuid.UUID`, version 4) different from what was sent.
     `Missing:` without the check, the bad value is echoed.
3. Body limit
   - `Test:` positive: a `POST /tickets` whose JSON body is exactly 65536 bytes (padding the description with spaces, which trimming removes, keeps it valid) answers 201.
     `Missing:` an off by one limit answers 413.
   - `Test:` negative rows: a 65537 byte body with its `Content-Length`, and a 70000 byte body sent chunked with no length. Each answers 413 `payload_too_large`, and the customer's ticket list is then empty.
     `Missing:` without the length check, or without the streaming count, the row answers 201 or 400 and, for 201, a ticket exists.
4. Routing and malformed bodies (negative) rows: `GET /nowhere` answers 404 `not_found`; `PUT /tickets` and `DELETE /tickets/1` answer 405 `method_not_allowed`; `POST /tickets` with body `{not json`, with a JSON array, and with an empty body each answer 400 `request_invalid`; none creates a ticket.
   `Missing:` the framework's default answers are JSON with `detail` only, not problem+json with these codes.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
