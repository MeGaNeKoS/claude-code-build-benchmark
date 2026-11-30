# Join, withdraw, list

As a person who finds a slot full, I join its waitlist, see my entries and their state, and withdraw one.

## Acceptance criteria

- `POST /v1/waitlist-entries` with a room ID and start is 201 with a `waiting` entry when the slot is full and the person can book it otherwise.
- Joining is refused with the codes in `ARCHITECTURE.md` (Waitlist): free seat 409 `slot_has_free_seats`, a booking that hour in any room 409 `already_booked_this_hour`, already waiting 409 `already_waiting`, and the booking codes for a missing room or a slot off the hour, closed, started, or too far ahead.
- `POST /v1/waitlist-entries/{id}/withdraw` by the owner makes it `withdrawn`; another person's or unknown is 404 `entry_not_found`; not waiting is 409 `entry_not_waiting`.
- `GET /v1/me/waitlist-entries` lists only the caller's entries with state and no position, with the booking list's date defaults.
- Booking a slot directly ends the person's waiting entries for that hour in other rooms as `dropped`.
- Deleting a room ends its waiting entries as `dropped`.
