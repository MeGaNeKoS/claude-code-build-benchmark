---
status: done
depends_on: [E05/S03/T01]
---

# Hourly schedule

## Done when

- `server/schedule` runs its jobs once at start and at each top of the hour in the system zone, waits on a timer between runs, logs a failed job with its cause and goes on, and returns when its context ends.
- `cmd/server` starts it alongside the HTTP server and stops it on the same shutdown path.
- Tests with a fake clock and fake jobs cover the startup run, the next run at the top of the hour, a failing job followed by a later successful run, and a stop during the wait ending under a time limit.
