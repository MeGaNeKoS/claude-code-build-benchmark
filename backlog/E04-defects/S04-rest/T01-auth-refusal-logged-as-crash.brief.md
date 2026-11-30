# Brief: E04/S04/T01 Bearer token refusals are logged as unhandled exceptions

Read this whole file and the ticket beside it.

## Must

1. `GET /tickets` with no `Authorization` header answers 401 `authorization_required`, and with an unknown bearer token 401 `authorization_invalid`, each with the same body and headers as now (`WWW-Authenticate: Bearer`, `X-Request-ID`, `application/problem+json`).
2. For those requests the server's output holds no `Exception in ASGI application`, no `Traceback`, and no `unhandled error` log line; each gets one access log line with status 401. Shown by running `.venv/Scripts/python -m unittest tests.accounts.test_bearer_token_negative` and showing its output.
3. Every `ProblemError` raised anywhere in handling a request, not only the two above, is answered by the one formatter with its own status and is not treated as unhandled.
4. A real unhandled exception is still logged with its cause and answered 500 `internal_error`. Shown by a run against a scratch app in `scratch/` that adds one route raising `RuntimeError` to the app `build_app` returns, deleted before the commit.
5. The whole suite passes in the foreground (`.venv/Scripts/python -m unittest discover -s tests -t .`), apart from `test_concurrent_wrong_passwords_are_bounded_at_five` if E04/S03/T01 is not yet committed. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. No test is added or changed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here." and "Git: init on main, signed commits, no push." and "Builds, lint, and tests run in the foreground."

### Change map

- **Responsibility**: `ticketdesk/server/rest/app.py` `create_rest_app` owns which handler answers which exception. A `ProblemError` gets its own handler, `answer_with_problem`, registered beside the others, so the catch all `Exception` handler is left for real unhandled errors.
- **Dependency**: no new edge.
- **Seam**: `GET /tickets` with a bad or missing token.
- **Reuse**: `answer_with_problem`, `problem_response`, `ProblemError` in `ticketdesk/server/rest/problem.py`.

## Report

For each Must by number: what you ran and what came back. Give the full output of the unittest runs, `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
