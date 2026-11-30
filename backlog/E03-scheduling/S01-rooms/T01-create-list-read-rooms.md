---
status: done
owner: roombooking-implementer
depends_on: [E02/S01/T04]
---

# Create, list, and read rooms

## Done when

- `POST /rooms` by the admin with `name`, `capacity`, and `hours` (an object keyed by lowercase weekday, each `{open, close}` whole hours; a missing day is closed) answers 201 with the room.
- A name empty or over 100 characters is refused 422 `invalid_room_name`; a name equal to a room not deleted is refused 409 `room_name_taken`.
- A capacity outside 1 to 1000 is refused 422 `invalid_capacity`.
- An hour outside 0 to 24, opening not before closing, or an unknown weekday key is refused 422 `invalid_opening_hours`.
- `GET /rooms` lists rooms not deleted, by name; `GET /rooms/{room_id}` reads one; an unknown or non numeric id answers 404 `room_not_found`.
- A person's `POST /rooms` answers 403 `admin_only`; without a token any of these answers 401. This is the first admin only route, so it carries the admin check that every later admin route reuses.
