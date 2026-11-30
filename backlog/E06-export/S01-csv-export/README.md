# CSV export

As the admin, I export the bookings of a date range, for all rooms or one, as a CSV file.

## Acceptance criteria

- `GET /v1/admin/bookings/export?from=&to=&room_id=` by the admin is 200 with `text/csv; charset=utf-8` and the attachment file name from `ARCHITECTURE.md` (Export); by a member it is 403.
- The header row is `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, then one row per booking whose slot starts in the local date range, inclusive, confirmed and cancelled, no waiting entries, in the stated order.
- `room_id` limits the rows to one room, a deleted one included; an unknown room is 404.
- Missing or bad dates, `to` before `from`, or more than 366 days is 422 naming the parameter.
- A room name or email starting with `=`, `+`, `-`, `@`, a tab, or a carriage return comes out with a leading `'`; a value with commas, quotes, or newlines reads back unchanged through a CSV reader.
- Times are RFC 3339 in the system zone, DST days included; `cancelled_at` is empty for confirmed bookings.
- An export of 100,000 bookings streams without holding them all in memory.
