---
status: done
owner: repo-implementer
depends_on: [E03/S04/T01]
---

# T02 Delete a room

## Done when

- `DELETE /rooms/{id}` by the admin for a room with no confirmed booking in a slot not started answers 204; a non admin gets 403.
- The room row remains, marked deleted; it leaves `GET /rooms`, and `GET /rooms/{id}`, its day view, booking and waitlist on it answer 404 `room_not_found`.
- A room with a confirmed future booking is refused 409 `room_has_future_bookings`, and stays as it was.
- Its name can be used by a new room afterwards.
- Deleting an already deleted or unknown room answers 404 `room_not_found`.
