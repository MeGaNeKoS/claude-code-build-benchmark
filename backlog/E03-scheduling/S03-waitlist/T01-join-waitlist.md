---
status: done
owner: repo-implementer
depends_on: [E03/S02/T05]
---

# T01 Join a waitlist and see my entries

## Done when

- `POST /waitlist` with `{"room_id","slot_start"}` for a full slot answers 201 with the entry id, room, slot start and end, status `waiting`. The body carries no position.
- A slot with a free seat is refused 409 `seats_available`.
- An hour where the caller holds a confirmed booking in any room is refused 409 `already_booked_that_hour`.
- A second entry for the same room and slot is refused 409 `already_waiting`.
- The slot checks of booking apply with the same codes: room, grid, started, horizon, opening hours.
- `GET /me/waitlist` lists the caller's waiting entries for slots not started, by slot start, with no position, and never another person's.
