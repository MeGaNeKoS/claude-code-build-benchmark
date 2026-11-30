---
status: done
depends_on: [E04/S02/T02]
---

# T01 Edit room

## Done when

- `PUT /v1/rooms/{roomID}` by the admin replaces the room's name, capacity, and hours and answers 200 with the new room; a member gets 403; a missing or deleted room gets 404.
- The create rules apply to the new values, `room_name_taken` included, with the room's own current name allowed.
- Refused with 409 `room_edit_strands_bookings`, the number of affected bookings in the body, and nothing changed: new hours that leave a confirmed booking for a slot not yet started outside them; a new capacity below the confirmed bookings of any slot not yet started.
- Bookings for slots already started, and cancelled bookings, never block an edit.
