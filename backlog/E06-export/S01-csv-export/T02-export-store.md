---
status: done
depends_on: [E06/S01/T01]
---

# Export store

## Done when

- `repositories/booking` reads a range's bookings in pages ordered by slot start, room name, creation, with the room name from the rooms table, deleted rooms included.
- Tests on a temporary SQLite file cover the order across page boundaries, the room filter, and both states.
