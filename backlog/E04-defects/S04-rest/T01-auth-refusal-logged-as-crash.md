---
status: done
owner: service
depends_on: [E05/S01/T02]
---

# T01 Bearer token refusals are logged as unhandled exceptions

## Failing case

`.venv/Scripts/python -m unittest tests.accounts.test_bearer_token_negative` passes, but for every 401 `authorization_required` and `authorization_invalid` the server log prints `Exception in ASGI application` with a full traceback ending in `AuthorizationRequiredError` or `AuthorizationInvalidError`. These refusals reach only the catch all `Exception` handler, which the framework runs as a server error handler that logs and re raises.

## Done when

- A `GET /tickets` with no `Authorization` header, and one with an unknown token, answer 401 with the same body and headers as now, and the server output for them holds no `Exception in ASGI application`, no `Traceback`, and no `unhandled error` line; each still gets its one access log line with status 401.
- A real unhandled exception is still logged with its cause and answered 500 `internal_error`.
- The suite still passes; `ruff check .` and `mypy --strict ticketdesk` pass; the work is one signed commit.
