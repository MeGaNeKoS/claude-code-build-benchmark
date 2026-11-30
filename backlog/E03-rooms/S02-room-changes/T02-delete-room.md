---
status: done
depends_on: [E03/S02/T01]
---

# T02 Delete room

## Done when

- `DELETE /v1/rooms/{roomID}` by the admin answers 204; a member gets 403; a missing or already deleted room gets 404.
- Refused with 409 `room_has_future_bookings` and nothing changed while the room has a confirmed booking for a slot not yet started; a cancelled one, or one for a started slot, does not block.
- After deletion: the room is absent from `GET /v1/rooms`; `GET /v1/rooms/{roomID}`, its day view, and booking it answer 404 `room_not_found`; a new room can take its name.
