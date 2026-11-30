---
status: done
owner: repo-implementer
depends_on: [E03/S02/T01]
---

# T03 My bookings

## Done when

- `GET /me/bookings` answers 200 with the caller's confirmed bookings whose slot has not ended, ordered by slot start, in the same shape as a created booking.
- Another person's bookings never appear.
- A booking whose slot has ended, shown with a stand in clock, no longer appears.
