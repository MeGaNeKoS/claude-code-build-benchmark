# Brief: E05/S02/T02 Comment tests

Read this whole file and the ticket beside it.

## Must

1. Comment positive tests, in `tests/tickets/test_comments_positive.py`, and negative tests, in `tests/tickets/test_comments_negative.py`, as listed under Tests.
2. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
3. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/tickets/` and may extend the shared ticket calls there and `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... every rule, every refusal with its reason ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/tickets/` owns these tests; comment, take, and resolve calls join the shared ticket calls there.
- **Dependency**: tests reach the service only through `tests/support/`.
- **Seam**: `POST /tickets/{id}/comments`, `GET /tickets/{id}/comments`, with `POST /tickets/{id}/take` and `/resolve` only to put a ticket in a status.
- **Reuse**: the shared helpers built in E05/S02/T01.

Facts read in the code: a comment body is 1 to 5000 characters after trimming; its field is `body.body`; comments are allowed on `open`, `in_progress`, `resolved` (closed is E05/S02/T04); the comment list answer is `{"comments": [...], "next_cursor": int | null}`, oldest first, `limit` 1 to 100, `cursor` at least 1.

## Tests

1. Comments
   - `Test:` positive rows by status `open`, `in_progress`, `resolved`: the opener and the agent each add a comment padded with spaces. Each answers 201 with an integer `id`, `ticket_id`, `author_id` equal to the author's account id (the opener's from sign up; the agent's equal to the ticket's `assignee_id` after take), the trimmed `body`, `created_at` equal to the clock in whole seconds with `Z`; the ticket's `GET /tickets/{id}` body is the same before and after.
     `Missing:` without storing, the list lacks it; without trimming, the body keeps its spaces; a comment that touches the ticket changes its body.
   - `Test:` positive: a body of exactly 5000 characters answers 201.
     `Missing:` an off by one limit refuses it.
   - `Test:` positive: five comments with the clock moved between them; the opener's and the agent's lists hold them oldest first (ids ascending); pages of `limit` 2 following `next_cursor` return all five exactly once, ending with a null `next_cursor`.
     `Missing:` another order breaks the ascending ids; a wrong cursor repeats or skips one.
   - `Test:` negative rows by the opener: empty body, body of only spaces, body of 5001 characters, body missing, body as a number. Each answers 400 `request_invalid` with an `errors` entry whose `field` is `body.body`; afterwards the list is empty.
     `Missing:` without the check, 201 and a listed comment.
   - `Test:` negative: customer B's comment and comment list on A's ticket, and any comment or list on an id that does not exist, answer 404 `not_found`; A's list is still empty.
     `Missing:` without visibility, B gets 201 or 200 and A's list holds B's comment.
   - `Test:` negative rows on `GET /tickets/{id}/comments`: `limit` 0, `limit` 101, `cursor` 0 each answer 400 `request_invalid`.
     `Missing:` without bounds, 200.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
