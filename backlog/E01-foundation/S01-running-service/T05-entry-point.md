---
status: done
depends_on: [E01/S01/T02, E01/S01/T03, E01/S01/T04]
---

# Entry point

## Done when

- `cmd/server` loads config, opens and migrates the database, builds the router, and serves; a config or database failure exits nonzero with the cause logged.
- An interrupt and SIGTERM reach one shutdown path: readiness turns 503, in-flight requests get 20 s, then connections are cut and the database closes; exit code is 0 after a clean drain.
- A test builds the binary, starts it as a child on a temporary database and free port, waits for `/readyz` to answer 200 under a time limit, sends an interrupt, and sees exit code 0 within the grace period.
- A test starts a slow request, sends the interrupt during it, and sees the request complete with 200 before the process exits.
- A test starts the binary with a required variable missing and sees a nonzero exit naming it.

## Notes

A test here can deliver an interrupt to a child process but not SIGTERM: test with the interrupt, and register SIGTERM on the same path.
