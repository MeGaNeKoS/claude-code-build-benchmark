---
status: done
owner: roombooking-implementer
depends_on: [E01/S01/T01]
---

# Start, serve, stop

## Done when

- `go run ./cmd/roombooking` with `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD` set listens on `ROOMBOOKING_ADDR`, default `127.0.0.1:8080`.
- Each missing required variable, an unknown time zone name, and an address that does not parse stops startup with exit code 1 and a message naming the variable.
- The database opens in WAL mode with foreign keys on, a 5 s busy timeout, and one open connection; goose migrations embedded from `migrations/` run at startup, and a second start on the same file runs none.
- `GET /healthz` answers 200. `GET /readyz` answers 200 when a database ping succeeds and 503 problem+json when it fails.
- Server timeouts and limits are those in the Runtime decisions of the architecture document; a body over 16 KiB answers 413 problem+json before it is read whole.
- An unknown path answers 404 and a wrong method 405, both problem+json.
- A handler panic is logged with its stack and answered with 500 problem+json, and the next request is served.
- One JSON log line per request, with the fields the story names.
- An interrupt or SIGTERM, both through one `signal.NotifyContext`, stops accepting connections and waits up to 15 s for requests in flight, then exits 0.
- `app.Build` takes the config and a clock and returns the program, so behavior tests can start it.

## Notes

The admin account from config is created by E02/S01/T04; this task only reads and checks the two variables.
