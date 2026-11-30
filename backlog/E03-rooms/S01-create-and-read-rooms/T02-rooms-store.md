---
status: done
depends_on: [E03/S01/T01]
---

# Rooms store

## Done when

- A migration creates the rooms table: ID, name, capacity, opening hours per weekday, deleted at; names unique ignoring case among rooms not deleted, by a partial unique index.
- `repositories/booking` implements the room functions the booking service declares: create, list not deleted, get by ID.
- Tests on a temporary SQLite file cover each function, two concurrent creates with one name (one wins, one gets the service's `name taken` error), and the round trip of every weekday's hours, closed days included.
