---
status: done
owner: implementer-repo
depends_on: [E01/S01/T01]
---

# T02 Startup and serving

## Done when

- With `TICKET_DESK_DATABASE_PATH` pointing at a file that does not exist, startup creates it with every migration applied, and a second start on the same file applies nothing new and starts.
- `TICKET_DESK_BIND` unset, the service listens on `127.0.0.1:8080`; set to an address, it listens there; set to something that is not an address, the process exits nonzero and the message names `TICKET_DESK_BIND`.
- A request to an unknown path answers 404, a known path with the wrong method answers 405, and a body over 64 KiB answers 413; each is `application/problem+json` with `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors` as `[]`.
- Every response carries `X-Request-Id`: the caller's value when it is 1 to 128 visible ASCII characters, otherwise a new UUID, and a problem body's `request_id` equals it.
- Each request writes one JSON log line to stdout with method, path, status, latency, and request id.
- A request that takes longer than 10 seconds is cut with a 503 problem response.
- A client that holds a connection open without finishing its headers is disconnected after 10 seconds.
- Ctrl+C while a slow request runs: the request still completes when it ends within 20 seconds, new connections are refused, and the process exits zero.

## Result

The real Ctrl+C trigger was not shown in a run: `GenerateConsoleCtrlEvent` from a probe did not reach the process. Grace, cut, refusal of new connections, exit 0, and pool close were shown with a stand-in shutdown trigger. SIGTERM was not run (Windows host).
