---
status: done
owner: repo-implementer
depends_on: [E06/S01/T01]
---

# T02 Service surface tests

## Done when

Tests in `tests/service/` hold, through the built program's handler:

- `GET /healthz` 200; `GET /readyz` 200 with the database open and 503 `not_ready` problem+json once the program's database is closed.
- An unknown route 404 `route_not_found` and a known route with the wrong method 405 `method_not_allowed` with its `Allow` header, both with every problem field the architecture document's Errors default lists, `instance` built from the request id.
- A body over 64 KiB 413 `request_too_large`; a body that is not JSON, has an unknown field, or trailing data 400 `invalid_request`.
- Every response carries `X-Request-Id`, and each request writes one JSON log line with the fields E01/S01/T02 lists; no token, password or query string appears in the log.
- Startup refuses invalid configuration naming the variable: each required variable unset and an unknown time zone through `config.Load`; an invalid admin email or password through `app.Build`.
- A missing or invalid token on a protected route is 401 `unauthenticated` with `WWW-Authenticate: Bearer`.

The `tests/harness` package this task creates builds the program for one test (fresh database file, stand-in clock, captured log) and holds the request helpers the later test tasks use.
