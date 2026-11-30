---
status: done
owner: repo-implementer
depends_on: [E03/S04/T02]
---

# T01 Export bookings as CSV

## Done when

- `GET /admin/exports/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` by the admin answers 200 `text/csv` with an attachment filename, a header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, and one row per booking whose slot start falls on a local date in the range, inclusive.
- `room_id` narrows to one room, a deleted one included; an id never used answers 404 `room_not_found`.
- Confirmed and cancelled bookings both appear; `cancelled_at` is empty for a confirmed one; no waitlist entry appears.
- Times are RFC 3339 in the system time zone; rows are ordered by slot start, room name, created at.
- A room name or email starting with `=`, `+`, `-`, `@`, tab or carriage return comes out with a leading `'`; commas, quotes and newlines in a value read back as the same value.
- A non admin gets 403; a missing or malformed date, `from` after `to`, or a span over 366 days is refused 400 `invalid_field` or 422 `export_range_too_long`.
