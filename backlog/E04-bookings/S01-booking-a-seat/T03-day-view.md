---
status: done
depends_on: [E04/S01/T01]
---

# T03 Day view

## Done when

- `GET /v1/rooms/{roomID}/days/{YYYY-MM-DD}` answers each slot of that local date inside the room's hours, in order, with start, end, capacity, and the number of confirmed bookings.
- For the admin, each slot also lists the emails of its confirmed bookings; for a member the response has no emails.
- A weekday the room is closed answers an empty list. Any date, past or beyond 30 days, is allowed.
- In a test zone with DST: the spring forward day has no slot for the skipped hour; the fall back day has two slots for the repeated hour, each with its own count.
- A date that is not a valid calendar date answers 422 naming the date; a missing room answers 404 `room_not_found`; no token answers 401.
