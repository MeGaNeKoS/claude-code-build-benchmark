---
status: done
owner: repo-implementer
depends_on: [E06/S03/T02]
---

# T03 Delete room tests

## Done when

Tests in `tests/rooms/` hold each criterion of E03/S04/T02 through `DELETE /rooms/{id}`: 204, 403, 401; afterwards every route on the room answers 404 `room_not_found` and the list omits it; `room_has_future_bookings` with the room unchanged; an in progress booking and a cancelled future booking do not block; the name reused; a second delete 404. Concurrent delete and booking of a future slot in the same room, repeated, always end with either the room deleted and the booking refused 404, or the booking made and the delete refused 409.
