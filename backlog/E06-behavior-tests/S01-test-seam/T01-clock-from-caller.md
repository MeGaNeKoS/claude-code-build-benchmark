---
status: done
owner: repo-implementer
depends_on: [E05/S01/T02]
---

# T01 The program takes its clock and job timer from its caller

## Done when

- `app.Build` receives the clock and the housekeeping timer from its caller, and no function in `app` calls `time.Now` or `time.After` itself; `cmd/roombooking` passes the wall clock and `time.After`.
- The binary behaves as before: it starts, its startup housekeeping run is logged, a booking is created with `created_at` at the current time, and an interrupt stops it with exit 0.
