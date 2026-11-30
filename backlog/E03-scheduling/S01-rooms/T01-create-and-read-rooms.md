---
status: done
owner: repo-implementer
depends_on: [E02/S01/T04]
---

# T01 Create and read rooms

## Done when

- `POST /rooms` by the admin with `{"name","capacity","opening_hours"}` answers 201 with the room, its id, and its hours.
- `POST /rooms` by a signed in non admin answers 403 `forbidden`; without a token 401.
- A name empty or over 100 characters, a capacity outside 1 to 500, an unknown weekday key, an hour outside 0 to 24, or `open >= close` is refused 400 `invalid_field` naming the field.
- A name equal, ignoring case, to a room not deleted is refused 409 `room_name_taken`.
- `GET /rooms` lists rooms not deleted, by name; `GET /rooms/{id}` returns one; an unknown id answers 404 `room_not_found`.
- A weekday missing from `opening_hours` is closed and reads back as closed.
