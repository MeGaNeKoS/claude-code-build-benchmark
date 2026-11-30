---
status: done
owner: roombooking-implementer
depends_on: [E03/S03/T02]
---

# Join the waitlist and list my entries

## Done when

- `POST /waitlist-entries` with `room_id` and `slot_start` answers 201 with the entry: id, room, slot start and end, `waiting`, joined at.
- It runs the slot checks of booking a seat with the same codes, except that a full slot is the required case.
- A slot with a free seat is refused 409 `slot_has_free_seats`; an hour where the caller holds a confirmed booking in any room 409 `already_booked_this_hour`; a room and slot the caller already waits for 409 `already_waiting`.
- `GET /me/waitlist-entries` lists the caller's `waiting` entries for slots not started, soonest first, with no position.
