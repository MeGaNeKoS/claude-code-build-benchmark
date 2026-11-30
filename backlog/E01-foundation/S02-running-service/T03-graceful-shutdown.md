---
status: done
owner: repo-implementer
depends_on: [E01/S02/T02]
---

# T03 Graceful shutdown

## Done when

- A test builds the binary, starts it as a child process, sends it an interrupt, and sees the process exit 0, log `stopped`, close the database, and refuse new connections on its port afterwards.
- A request whose handler is already running when shutdown begins gets its full response, and the serve loop returns cleanly once it has. Tested at `serve` in package `main`, through the same cancellation the signal triggers, since no route can hold a request open.
- Once shutdown has started, `/readyz` answers 503.
- A request still running when the 15 second grace period ends is cut, and the process still exits.
- SIGTERM is registered on the same shutdown path as the interrupt, in the one call that subscribes to signals.

A request whose headers are still arriving when shutdown begins is closed by `net/http` without an answer (`net/http/server.go`, the `shuttingDown` check after `readRequest`); no server built on it can drain such a request.
