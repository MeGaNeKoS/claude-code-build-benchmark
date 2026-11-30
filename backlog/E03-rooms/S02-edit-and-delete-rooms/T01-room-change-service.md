---
status: done
depends_on: [E04/S01/T02]
---

# Room change service

## Done when

- `services/booking` offers replace room and delete room; the stranding rule is a function over the new room and the confirmed booking counts of its future slots, returning the stranded slots.
- The decision runs inside the store's write transaction, as `ARCHITECTURE.md` (Storage) describes.
- Table tests with a fake store cover: capacity lowered to exactly the booked count (allowed), one below (refused), hours narrowed past a booked slot (refused), past a booked past slot (allowed), more than 20 stranded slots (20 listed plus the count), delete with and without future bookings.
