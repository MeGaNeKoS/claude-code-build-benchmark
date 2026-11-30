---
status: done
owner: roombooking-implementer
depends_on: [E03/S05/T02]
---

# Export bookings

## Done when

- `GET /admin/bookings.csv?from=&to=&room_id=` by the admin answers 200 `text/csv` with a header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, then one row per confirmed or cancelled booking whose slot starts in the local date range, inclusive, ordered by slot start then id.
- `room_id` limits it to one room; deleted rooms are included. Waitlist entries never appear.
- Times are RFC 3339 in the system zone; a booking not cancelled has an empty `cancelled_at`.
- A cell starting with `=`, `+`, `-`, `@`, tab, or carriage return is written with a leading `'`.
- Missing or malformed dates are refused 400 `invalid_date`; `from` after `to` or more than 366 days apart 422 `invalid_date_range`; an unknown room 404.
- A person's request answers 403. The body streams rather than being built whole.
