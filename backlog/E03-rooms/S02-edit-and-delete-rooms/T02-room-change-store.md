---
status: done
depends_on: [E03/S02/T01]
---

# Room change store

## Done when

- `repositories/booking` implements replace and soft delete in one write transaction each, loading the future confirmed counts per slot and calling the service's decision before writing.
- Tests on a temporary SQLite file cover each path and a concurrent booking and capacity cut on the same slot, ending with either the booking refused or the edit refused, never a slot over capacity.
