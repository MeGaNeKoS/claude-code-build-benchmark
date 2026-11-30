---
status: done
depends_on: [E04/S02/T01]
---

# Change booking store

## Done when

- `repositories/booking` implements cancel and reschedule, each in one write transaction that loads what the decision needs, calls it, and writes its outcome; a refused or failed reschedule writes nothing.
- Tests on a temporary SQLite file cover each path and concurrent reschedules into the last seat.
