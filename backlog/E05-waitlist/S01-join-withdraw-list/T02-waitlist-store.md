---
status: done
depends_on: [E05/S01/T01]
---

# Waitlist store

## Done when

- A migration creates the waiting entries table: ID, room, account, slot start, state, joined at, ended at, with a partial unique index on account, room, and slot start for waiting entries.
- `repositories/booking` implements join and withdraw in one write transaction each, a person's entries in a range, and the drops inside the book and delete room transactions.
- Tests on a temporary SQLite file cover each function and two concurrent joins by one person for one slot (one succeeds).
