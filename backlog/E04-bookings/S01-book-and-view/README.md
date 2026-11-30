# Book and view

As a person, I book a seat in a slot and see how full a room is on a day and what I have booked; as the admin, I also see who booked each slot.

## Acceptance criteria

- `POST /v1/bookings` with a room ID and an RFC 3339 start is 201 with the confirmed booking, when every rule in `ARCHITECTURE.md` (Bookings) passes.
- Each refusal in that list answers its status and code: `room_not_found`, `slot_not_on_hour`, `slot_closed`, `slot_started`, `slot_too_far_ahead`, `already_booked_this_hour`, `slot_full`; a start without an offset is 422.
- The 30 day limit is by local date: a slot on today plus 30 days is accepted, today plus 31 refused. A slot starting now is refused; one starting one second from now is accepted.
- When the last seat is contested by concurrent requests, exactly capacity bookings succeed and the rest get `slot_full`; when one person books the same hour twice concurrently, in one room or two, exactly one succeeds.
- `GET /v1/rooms/{id}/slots?date=` lists the open slots of that local date with capacity and seats taken; the admin also sees each confirmed booking's ID and email; a member does not. DST dates list 23 or 25 slots for a room open all day.
- `GET /v1/me/bookings` lists only the caller's bookings, by start, with the default and limit on the date range from `ARCHITECTURE.md`.
