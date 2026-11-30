---
status: done
depends_on: [E01/S01/T01]
---

# Database

## Done when

- `infrastructure/sqlite` opens a database file with WAL, foreign keys on, and a 5 s busy timeout, and every write transaction it begins takes the write lock at its start.
- `migrations/` embeds its SQL files; opening runs every pending goose migration, and running it again on a migrated file changes nothing.
- A test shows two concurrent write transactions on one file never interleave: the second waits for the first, then succeeds.
- A test shows a file that cannot be opened or migrated gives an error, not a half migrated database.
- A ping function exists for readiness.
