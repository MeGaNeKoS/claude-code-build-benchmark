---
status: done
owner: repo-implementer
depends_on: [E01/S01/T01]
---

# T02 Service starts, reports health, stops cleanly

## Done when

- `go run ./cmd/roombooking` with the configuration variables from the architecture document set listens on `ROOMBOOKING_ADDR`, and creates the database file with its pragmas.
- Each required variable unset, and `ROOMBOOKING_TIMEZONE` set to an unknown zone, makes the process exit nonzero with a message naming the variable.
- `GET /healthz` answers 200. `GET /readyz` answers 200 with the database reachable and 503 with a problem body when the ping fails.
- An unknown route answers 404 as `application/problem+json`.
- Each request writes one JSON log line with request id, method, route pattern, status, duration, bytes, remote address, and the response carries `X-Request-Id`.
- A request body over 64 KiB is refused with 413 before it is read whole.
- A handler panic is logged with its stack, answered 500 as problem+json, and the server keeps serving.
- An interrupt and a SIGTERM both go through one shutdown path: in flight requests finish within 15 s, the database closes, the process exits 0.

## Notes

Server timeouts and limits are in the architecture document's Defaults.
