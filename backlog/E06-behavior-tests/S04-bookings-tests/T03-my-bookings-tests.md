---
status: done
owner: repo-implementer
depends_on: [E06/S04/T02]
---

# T03 My bookings tests

## Done when

Tests in `tests/bookings/` hold each criterion of E03/S02/T03 through `GET /me/bookings`, with the stand-in clock: only the caller's confirmed bookings in slot order; a cancelled booking absent; a slot in progress listed until its end and absent from its end on; a booking in a room deleted later still listed with the room name; 401.
