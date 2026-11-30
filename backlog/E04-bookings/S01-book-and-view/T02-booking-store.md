---
status: done
depends_on: [E04/S01/T01]
---

# Booking store

## Done when

- A migration creates the bookings table: ID, room, account, slot start, state, created at, cancelled at, with a partial unique index on account and slot start for confirmed bookings.
- `repositories/booking` implements book in one write transaction (load the slot's confirmed count and the room, call the service's decision, insert), seats taken per slot for a room and range, confirmed bookings per slot for the admin view, and a person's bookings in a range.
- Tests on a temporary SQLite file cover each function and the two concurrency criteria of the story: many goroutines for the last seats, and one person booking the same hour in two rooms at once.
