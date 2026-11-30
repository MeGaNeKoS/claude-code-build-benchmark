# Cancel and reschedule

As a person, I cancel my booking or move it to another slot, in the same room or another, until it starts; a move that is refused leaves my booking as it was.

## Acceptance criteria

- `POST /v1/bookings/{id}/cancel` by the owner before the start makes it `cancelled` with a cancelled at time; at or after the start it is 422 `slot_started`; on a cancelled booking 409 `booking_cancelled`; another person's or an unknown ID is 404 `booking_not_found`.
- `POST /v1/bookings/{id}/reschedule` with a room ID and start moves the booking, keeping its ID, when the target passes every booking rule; the person's own booking being moved does not count for the one per hour rule, so a move to the same hour in another room works.
- Any refusal of a reschedule leaves the booking's room and start unchanged, shown by reading it back; a full target is 409 `slot_full`; the same slot is 422 `reschedule_unchanged`.
- A cancelled booking's seat is free for a new booking at once.
- Concurrent reschedules into the last seat of a slot: exactly one succeeds.
