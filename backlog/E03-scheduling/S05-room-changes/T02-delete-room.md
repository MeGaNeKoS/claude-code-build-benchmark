---
status: done
owner: roombooking-implementer
depends_on: [E03/S05/T01]
---

# Delete a room

## Done when

- `DELETE /rooms/{room_id}` by the admin answers 204 when no confirmed booking is in a slot not started; afterwards the room is absent from `GET /rooms`, reads and bookings answer 404, and its name can be used again.
- With such a booking it is refused 409 `room_has_future_bookings` and the room is unchanged.
- The room's past and cancelled bookings stay on record.
- A person's request answers 403; an unknown or already deleted room 404.
