---
status: done
depends_on: [E02/S02/T01]
---

# Rooms service

## Done when

- `services/booking` holds the room rules (name, capacity, opening hours).
- `Service` offers create room, list rooms, get room, taking its store, clock, random source, and system zone as constructor parameters.
- Table tests cover each rule's positive and negative rows.
- Every product error is a typed error of this package.

## Notes

The hour grid (on the hour, open slot, the open slots of a local date, DST days) is built and tested with its first caller, the booking service, in E04/S01/T01; the story's grid criterion is checked there.
