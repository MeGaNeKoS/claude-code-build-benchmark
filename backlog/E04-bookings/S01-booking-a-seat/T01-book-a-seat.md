---
status: done
depends_on: [E03/S01/T01]
---

# T01 Book a seat

## Done when

- `POST /v1/bookings` with a room id and an RFC 3339 start answers 201 with the booking id, room id, start and end in the system zone, status `confirmed`, and `created_at`.
- Refused, each with its code: a start not on a local hour, 422 `start_not_on_the_hour`; a start at or before now, 422 `slot_started`; a start later than now plus 720 hours, 422 `beyond_booking_window`; a slot outside the room's hours for its local weekday, 422 `outside_opening_hours`; a missing room, 404 `room_not_found`; a slot holding capacity confirmed bookings, 409 `slot_full`; a person already holding a confirmed booking for that slot start in any room, 409 `already_booked_this_hour`. Exactly now plus 720 hours is accepted.
- A start given with a different offset for the same instant books the same slot.
- Capacity plus 5 concurrent requests from different people for one slot give exactly capacity successes and `slot_full` for the rest; 5 concurrent requests from one person for one hour in different rooms give one success.
- In a test zone with DST: on the fall back day both occurrences of the repeated hour are bookable as separate slots; on the spring forward day no start falls in the skipped hour.
- Without a token, 401.
- The hour grid and the booking window are a table test beside their code, DST days included.
