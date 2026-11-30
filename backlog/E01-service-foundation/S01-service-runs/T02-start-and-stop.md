---
status: done
owner: service-implementer
depends_on: [E01/S01/T01]
---

# Start and stop

## Done when

- With `AGENT_EMAIL` and `AGENT_PASSWORD` set and nothing else, `npm start` logs JSON, listens on `127.0.0.1:3000`, and creates `./data/tickets.db` with the users, sessions, tickets, and comments tables, `PRAGMA user_version` at 1, and `PRAGMA journal_mode` `wal`.
- A second start on the same file applies nothing and starts normally.
- With `AGENT_EMAIL` unset, or `PORT=abc`, the process exits nonzero and its message names the variable.
- `GET /nope` answers `404`, `Content-Type: application/problem+json`, body with `type`, `title`, `status` 404, `detail`, `code` `not_found`, `request_id`, and `errors: []`.
- A JSON body over 64 KiB answers a problem+json `413 payload_too_large` before it is read whole; a malformed JSON body answers `400 request_invalid`.
- A route that throws answers a problem+json `500 internal_error` with no cause in the body, the cause is in the log, and the next request is served.
- A client that opens a connection and sends no headers is cut after 10 seconds.
- Shutdown with a request in flight lets it finish, then the process exits 0; a request still running at 10 seconds is cut and the process exits 0.

## Notes

The throwing route, the slow request, and shutdown are shown through a scratch entry in an ignored folder, deleted after the run. On this Windows machine a signal from another process ends Node without running its handler, so the scratch entry calls the shutdown function the SIGTERM and SIGINT handlers call.
