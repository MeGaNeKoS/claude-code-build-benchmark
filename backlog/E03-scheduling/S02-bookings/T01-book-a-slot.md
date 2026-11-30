---
status: done
owner: repo-implementer
depends_on: [E03/S01/T01]
---

# T01 Book a slot

## Done when

- `POST /bookings` with `{"room_id","slot_start"}` answers 201 with booking id, room id, room name, slot start and end in the system time zone, status `confirmed`, and created at.
- Refusals, each with its code: unknown or deleted room 404 `room_not_found`; a start not on a local hour boundary 422 `slot_not_on_grid`; a start at or before now 422 `slot_started`; a start later than now plus 30 calendar days 422 `slot_beyond_horizon`; a start outside the weekday's opening hours 422 `outside_opening_hours`; capacity reached 409 `slot_full`; the person already holds a confirmed booking with the same slot start in any room 409 `already_booked_that_hour`.
- A `slot_start` that is not RFC 3339 is refused 400 `invalid_field`.
- With capacity 1 and many concurrent requests from different accounts for the same slot, exactly one gets 201 and the rest get `slot_full`.
- On a fall back day both instances of the repeated hour book as separate slots when open; on a spring forward day the missing hour cannot be given, since no instant maps to it.
