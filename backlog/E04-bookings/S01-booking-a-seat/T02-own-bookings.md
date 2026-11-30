---
status: done
depends_on: [E04/S01/T01]
---

# T02 Own bookings

## Done when

- `GET /v1/me/bookings` answers the caller's confirmed bookings whose slot has not ended, ordered by start, each with room id, room name, start, end, and status.
- Another person's bookings never appear; a booking whose slot has ended on the test clock no longer appears; a cancelled booking does not appear.
- With no bookings, an empty list and 200.
