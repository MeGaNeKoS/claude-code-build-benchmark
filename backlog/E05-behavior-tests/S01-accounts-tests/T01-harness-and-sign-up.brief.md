# Brief: E05/S01/T01 Test harness and sign up tests

Read this whole file, the ticket beside it, and `backlog/E05-behavior-tests/README.md`.

## Must

1. `tests/support/` gives every test a running service: `build_app(config, clock)` from `ticketdesk/composition.py` over a fresh SQLite file in a new temporary folder, a stand in clock the test sets and moves, served by uvicorn on a loopback port the OS picks, inside the test process. Startup waits for the server to report it is started, under a time limit that fails the test. On every exit, a failed assertion included, the server is stopped, its thread joined under a limit, and the temporary folder removed.
2. `tests/support/` gives tests an HTTP client over stdlib `urllib` that returns the status, the headers, and the decoded JSON body for success and error answers alike, sends an optional bearer token and optional extra headers, and builds paths and query strings with `urllib.parse`, never by joining text.
3. `tests/support/` gives tests a way to start several requests at once (started together behind a barrier) and collect every answer, waiting under a time limit that fails the test.
4. Sign up positive tests, in `tests/accounts/test_sign_up_positive.py`, as listed under Tests.
5. Sign up negative tests, in `tests/accounts/test_sign_up_negative.py`, as listed under Tests, the race included.
6. `.venv/Scripts/python -m unittest discover -s tests -t .` runs these tests in the foreground and they pass. A test that fails because the built code is wrong is reported with its output; the code under `ticketdesk/` is not changed.
7. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/` only and changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/support/` owns starting and stopping the service for a test, the stand in clock, the HTTP client, and starting requests together; nothing else. `tests/accounts/` owns the accounts behavior tests. Each folder under `tests/` is a package (`__init__.py`) so discovery with `-t .` imports them as `tests.<part>.<module>`.
- **Dependency**: tests -> `ticketdesk.composition.build_app`, `ticketdesk.infrastructure.config.settings.Config`, and the `Clock` protocol in `ticketdesk/pkg/clock/clock.py`. No test imports any other `ticketdesk` module, and no test reads the database directly unless a Must says so.
- **Boundary**: the HTTP API on loopback; the test sends JSON and reads JSON, exactly as a caller does.
- **Seam**: `POST /accounts` and `POST /sessions` on the served app.
- **Reuse**: `build_app(config: Config, clock: Clock) -> FastAPI`; `Config(database_path=..., agent_email=..., agent_password=...)`; uvicorn's `Server` and `Config`; stdlib `unittest`, `urllib.request`, `urllib.parse`, `json`, `tempfile`, `threading`, `concurrent.futures`.

### Function plan

- A stand in clock class with `now()`, a way to set it, and a way to move it by a `timedelta`; it starts at a fixed whole second UTC time.
- A context manager that takes the stand in clock (and optionally an agent password) and yields a client bound to the running service; it builds, serves, waits, and on exit stops and cleans up, in that order.
- The client's request method takes method, path, optional JSON body, optional token, optional query mapping, optional headers, and returns a small reply value with status, headers, and JSON body.
- A function that takes a sequence of zero argument callables, starts them together, and returns their results in the same order, failing the test on timeout.

## Tests

Assert what the caller sees. "Not created" is shown through the API: the email can still sign up, or the first password still signs in and the second does not.

4. Positive (`test_sign_up_positive.py`)
   - `Test:` sign up with a mixed case email and a valid password on a fresh service. Observe 201, an integer `id`, `email` lowercased, `role` `customer`, `created_at` equal to the stand in clock in whole seconds ending in `Z`; then sign in with that password answers 201.
     `Missing:` without the account stored, sign in answers 401; without lowercasing, `email` differs; without the role, `role` is absent or different.
   - `Test:` rows for a password of exactly 12 and exactly 128 characters each answer 201 and then sign in.
     `Missing:` with an off by one length check, one of the rows answers 400.
5. Negative (`test_sign_up_negative.py`)
   - `Test:` rows: email not an address, password of 11 characters, password of 129 characters, email missing, password missing, email as a number. Each answers 400 `request_invalid`, with an entry in `errors` whose `field` names the offending body field. After each, signing up that same email with a valid password answers 201 (rows with no usable email skip this).
     `Missing:` without the check, the row answers 201 and the later sign up answers 409.
   - `Test:` sign up an email, then sign it up again with the same letters in another case and a different password. Observe 409 `email_taken`; the first password signs in and the second answers 401 `invalid_credentials`.
     `Missing:` without uniqueness, the second answers 201; without lowercasing before the check, the second answers 201.
   - `Test:` race: the same email, two different passwords, two sign ups started together; repeat at least 10 rounds with a new email each. Each round gives exactly one 201 and one 409 `email_taken`, and exactly one of the two passwords signs in.
     `Missing:` without the unique rule holding under concurrency, a round gives two 201 answers, or both passwords fail or both succeed.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
