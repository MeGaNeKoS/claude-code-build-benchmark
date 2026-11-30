---
status: done
owner: roombooking-implementer
depends_on: [E03/S02/T01]
---

# My bookings

## Done when

- `GET /me/bookings` answers 200 with the caller's confirmed bookings whose slot has not ended, soonest first, each with id, room id and name, slot start and end, created at.
- Cancelled bookings, ended slots, and other people's bookings are absent.
