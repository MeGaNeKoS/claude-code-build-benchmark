---
status: done
depends_on: [E01/S01/T01]
---

# HTTP server

## Done when

- `server/rest` builds the router with `GET /healthz` and `GET /readyz`; readiness is 200 when its injected check passes and the server is not draining, else 503.
- One problem+json formatter (RFC 9457, `code` extension member, optional `errors` list of `{field, code}`) maps product errors to status codes as `ARCHITECTURE.md` (HTTP server) lists; no handler writes an error body itself.
- Middleware: request ID and `X-Request-Id` header, one JSON request log line per request with the route pattern, panic recovery with a logged stack and a 500 problem when no output has started, a 64 KiB body limit giving 413.
- An unknown route is a 404 problem, a wrong method a 405 problem.
- Server timeouts are named constants with the values in `ARCHITECTURE.md`.
- Tests through `httptest` cover each line above, positive and negative files apart.
