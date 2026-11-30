---
status: done
owner: repo-implementer
depends_on: [E03/S02/T01]
---

# T02 Day view

## Done when

- `GET /rooms/{id}/days/{date}` with a `YYYY-MM-DD` date answers 200 with every open slot of that local date: start, end, capacity, seats taken (confirmed bookings only).
- For the admin, each slot also lists the emails of its confirmed bookers; for anyone else, no email appears in the body.
- A closed weekday answers an empty slot list.
- On the fall back date the repeated hour appears twice with distinct offsets; on the spring forward date the missing hour does not appear.
- A date not in `YYYY-MM-DD` form, or not a real date, is refused 400 `invalid_field`; an unknown or deleted room 404 `room_not_found`.
