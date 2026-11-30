# Brief: E05/S01/T02 Sign in and bearer token tests

Read this whole file and the ticket beside it.

## Must

1. Sign in positive tests, in `tests/accounts/test_sign_in_positive.py`, as listed under Tests.
2. Sign in negative tests, in `tests/accounts/test_sign_in_negative.py`, as listed under Tests, the race included.
3. Bearer token tests, in `tests/accounts/test_bearer_token_positive.py` and `tests/accounts/test_bearer_token_negative.py`, as listed under Tests.
4. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
5. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/accounts/` and may extend `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/accounts/` owns these tests; `tests/support/` stays as built in E05/S01/T01.
- **Dependency**: as in E05/S01/T01: tests reach the service only through `tests/support/`'s running service and client.
- **Seam**: `POST /sessions`, and `GET /tickets` as the route that checks a token.
- **Reuse**: the running service, stand in clock, client, and start together helper in `tests/support/`.

Facts read in the code: the failure bound is 5 failures per email within 15 minutes, counted by the request clock (`ticketdesk/services/accounts/sign_in_limit.py`); a token lives 24 hours and is active while now < `expires_at` (`ticketdesk/services/accounts/accounts.py`); `bearer_token` in `ticketdesk/server/rest/authentication.py` gives `authorization_required` for no header and `authorization_invalid` for a scheme other than bearer, an empty token, or surrounding spaces.

## Tests

1. Positive (`test_sign_in_positive.py`)
   - `Test:` sign up, then sign in with the email in another letter case. Observe 201, a non empty `token`, `token_type` `Bearer`, `expires_at` equal to the clock plus 24 hours in whole seconds with `Z`; `GET /tickets` with that token answers 200.
     `Missing:` without the session stored, `GET /tickets` answers 401; without case folding, sign in answers 401.
   - `Test:` four wrong passwords, then the right one (201), then four more wrong passwords each answer 401 `invalid_credentials`, and the right one then answers 201.
     `Missing:` without clearing on success, the second batch reaches the bound and the last answers 429.
   - `Test:` five wrong passwords, then move the clock 15 minutes past the first failure; the right password answers 201.
     `Missing:` without the failures expiring, it answers 429.
2. Negative (`test_sign_in_negative.py`)
   - `Test:` rows: wrong password for a real account, unknown email, text that is not an email. Each answers 401 `invalid_credentials` with `WWW-Authenticate: Bearer`, and the bodies are equal once `request_id` and `instance` are removed.
     `Missing:` with distinct answers for unknown email and wrong password, the bodies differ.
   - `Test:` five wrong passwords, then the right password answers 429 `rate_limited`, and a sixth wrong one also answers 429; another email is not affected (its sign in answers 201).
     `Missing:` without the bound, the right password answers 201.
   - `Test:` race: ten wrong password sign ins for one email started together. Observe at most five 401 `invalid_credentials` answers, every other answer 429 `rate_limited`, and then the right password answers 429.
     `Missing:` without the bound holding under concurrency, more than five answer 401.
3. Bearer token (`test_bearer_token_positive.py`, `test_bearer_token_negative.py`)
   - `Test:` positive: with the clock moved to 1 second before `expires_at`, `GET /tickets` answers 200; the scheme written `bearer` in lower case also answers 200.
     `Missing:` with expiry at or before that second, it answers 401.
   - `Test:` negative rows on `GET /tickets`: no `Authorization` header gives 401 `authorization_required`; `Basic <token>`, `Bearer ` with nothing after it, and `Bearer` followed by an unknown token give 401 `authorization_invalid`; the issued token with the clock at exactly `expires_at` gives 401 `authorization_invalid`. Each answer carries `WWW-Authenticate: Bearer`.
     `Missing:` without the token check, the row answers 200; without the header, `WWW-Authenticate` is absent.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
