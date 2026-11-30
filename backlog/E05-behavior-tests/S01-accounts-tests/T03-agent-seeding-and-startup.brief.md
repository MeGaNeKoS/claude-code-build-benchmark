# Brief: E05/S01/T03 Agent seeding and startup tests

Read this whole file and the ticket beside it.

## Must

1. Agent seeding positive tests, in `tests/accounts/test_agent_seeding_positive.py`, as listed under Tests.
2. Startup negative tests, in `tests/accounts/test_startup_negative.py`, as listed under Tests.
3. `.venv/Scripts/python -m unittest discover -s tests -t .` runs in the foreground and every test passes, except a test that fails because the built code is wrong: that one is reported with its output, and the code under `ticketdesk/` is not changed.
4. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task adds or changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. This task adds files under `tests/accounts/` and may extend `tests/support/`; it changes nothing under `ticketdesk/`, `migrations/`, or `pyproject.toml`. You do no work beyond this brief.

Quoted from the user: "Test the service the way a caller uses it, through the HTTP API with the real database ... write no unit tests of single functions." and "Builds, lint, and tests run in the foreground. Never run a docker command here." and from the first request: "Git: init on main, signed commits, no push."

### Change map

- **Responsibility**: `tests/support/` gains two things: the running service can be started over a database file the test keeps (so a second start reuses it), and a helper runs `python -m ticketdesk` as a child process with an environment the test gives, returning exit code, stdout, and stderr under a time limit that fails the test. `tests/accounts/` owns the tests.
- **Dependency**: as in E05/S01/T01. The child process gets an environment built from the parent's with every `TICKETDESK_` variable removed and then only the test's own set, so the developer's shell cannot change a result. Its working directory is the repository root and its interpreter is `sys.executable`.
- **Seam**: positive cases go through the running service (`build_app` served, then `POST /sessions`, `POST /tickets`, `POST /tickets/{id}/take`); negative cases go through the process entry `python -m ticketdesk`.
- **Reuse**: `tests/support/`; `subprocess.run` with an argument list, never a shell string.

Facts read in the code (`ticketdesk/__main__.py`, `ticketdesk/composition.py`, `ticketdesk/infrastructure/config/settings.py`): a configuration error exits 2 and prints `ticketdesk: configuration error: <VARIABLE>: <reason>` to stderr for each problem; a startup error exits 1 and prints `ticketdesk: startup failed: <reason>`; required variables are `TICKETDESK_DATABASE_PATH`, `TICKETDESK_AGENT_EMAIL`, `TICKETDESK_AGENT_PASSWORD`; `TICKETDESK_PORT` is 1 to 65535; `TICKETDESK_LOG_LEVEL` is one of `DEBUG`, `INFO`, `WARNING`, `ERROR`; an invalid agent email or password and an agent email held by a customer are startup errors naming `TICKETDESK_AGENT_EMAIL` or `TICKETDESK_AGENT_PASSWORD`; a database that stays locked through the 5 second busy timeout during seeding is a startup error naming `TICKETDESK_DATABASE_PATH`. A child process that starts successfully would serve forever, so no negative row may succeed; give every row a free port so a wrongly successful start cannot collide, and kill it at the limit.

## Tests

1. Positive (`test_agent_seeding_positive.py`)
   - `Test:` fresh database: the configured agent signs in (201); a customer opens a ticket and the agent's take answers 200 with `status` `in_progress` and a non null `assignee_id` different from the customer's `owner_id`.
     `Missing:` without seeding, the agent's sign in answers 401; seeded with the wrong role, take answers 403.
   - `Test:` start over a kept database with agent password A, sign up a customer and open a ticket, stop; start again over the same file with agent password B. The agent with B answers 201, with A answers 401 `invalid_credentials`; the customer still signs in and still sees the ticket.
     `Missing:` without the password reset, B answers 401; with seeding that recreates data, the customer or ticket is gone.
2. Negative (`test_startup_negative.py`), each a row run through the child process; each asserts the exit code, that stderr contains the named variable, and that neither stderr nor stdout contains `Traceback`:
   - `Test:` rows with exit 2: `TICKETDESK_DATABASE_PATH` missing, `TICKETDESK_AGENT_EMAIL` missing, `TICKETDESK_AGENT_PASSWORD` missing, `TICKETDESK_PORT` `0`, `TICKETDESK_PORT` `not-a-port`, `TICKETDESK_LOG_LEVEL` `LOUD`.
     `Missing:` without config validation, the process starts (killed at the limit) or dies with a traceback.
   - `Test:` rows with exit 1: `TICKETDESK_AGENT_EMAIL` `not-an-email` names `TICKETDESK_AGENT_EMAIL`; `TICKETDESK_AGENT_PASSWORD` of 11 characters names `TICKETDESK_AGENT_PASSWORD`; an agent email that a customer signed up with on that database (made through the running service first) names `TICKETDESK_AGENT_EMAIL`; a database file on which another connection holds `BEGIN IMMEDIATE` for the whole run names `TICKETDESK_DATABASE_PATH`.
     `Missing:` without the check, the process starts, or exits with a traceback.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest run, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output. Report any test that fails on the built code with its output, and do not change the code under `ticketdesk/`.
