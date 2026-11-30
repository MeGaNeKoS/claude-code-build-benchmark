---
status: done
owner: roombooking-implementer
depends_on: [E03/S01/T01]
---

# Book a seat

## Done when

- `POST /bookings` with `room_id` and `slot_start` (RFC 3339 with offset) answers 201 with the booking: id, room, slot start and end in the system zone, status `confirmed`, created at.
- Refusals, each problem+json with its code:
  - unknown or deleted room: 404 `room_not_found`;
  - `slot_start` not RFC 3339: 400 `invalid_slot_start`;
  - not on a local wall clock hour: 422 `slot_not_on_hour`;
  - outside that weekday's opening hours, or a closed day: 422 `outside_opening_hours`;
  - already started: 422 `slot_started`;
  - local date later than today plus 30 days: 422 `slot_too_far_ahead`;
  - confirmed bookings equal to capacity: 409 `slot_full`, with a detail saying the waitlist is open;
  - the caller already holds a confirmed booking with the same slot start in any room: 409 `already_booked_this_hour`.
- On a day clocks go forward, the skipped hour is refused `slot_not_on_hour`; on a day clocks go back, both repeated hours are bookable as distinct slots by their offsets.
- Many simultaneous requests for the last seat produce exactly one 201; many simultaneous requests by one person for one hour in different rooms produce exactly one 201.
