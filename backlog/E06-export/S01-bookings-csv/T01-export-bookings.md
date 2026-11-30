---
status: done
depends_on: [E05/S01/T03, E03/S02/T02]
---

# T01 Export bookings

## Done when

- `GET /v1/admin/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` by the admin answers 200, `text/csv; charset=utf-8`, an attachment filename, a header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, and one row per booking whose slot starts on a local date from `from` to `to` inclusive, ordered by slot start then booking id.
- Confirmed and cancelled bookings both appear; waitlist entries never do; `cancelled_at` is empty for a confirmed booking; instants are RFC 3339 in the system zone.
- `room_id` limits the rows to one room, a deleted room included, and the deleted room's bookings carry its name.
- A room name or email starting with `=`, `+`, `-`, `@`, a tab, or a carriage return reads back with a leading single quote; a value holding commas, quotes, or line breaks reads back unchanged through a CSV reader.
- Refused: a member, 403; no token, 401; `from` or `to` missing or not a valid date, `to` before `from`, or more than 366 days apart, 422 naming the parameter; a `room_id` that is not a number or names no room, 404 `room_not_found`.
- A range with no bookings answers the header row alone.
- The formula neutralization rule is a table test beside its code, every leading character listed.
