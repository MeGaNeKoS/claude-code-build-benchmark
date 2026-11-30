---
status: done
owner: roombooking-implementer
depends_on: [E03/S02/T01]
---

# Day view

## Done when

- `GET /rooms/{room_id}/slots?date=YYYY-MM-DD` answers 200 with every slot of that local date in opening hours, in order: start, end, capacity, `seats_taken` counting confirmed bookings.
- For the admin, each slot also lists the email of each confirmed booking; for a person it does not.
- A closed day answers an empty list. Any date is accepted, past or future.
- On a day clocks go forward the skipped hour is absent; on a day clocks go back the repeated hour appears twice with different offsets.
- A missing or malformed date is refused 400 `invalid_date`; an unknown or deleted room answers 404.
