# Create and read rooms

As the admin, I create rooms with a name, a capacity, and opening hours per weekday; as anyone signed in, I list rooms and read one.

## Acceptance criteria

- `POST /v1/rooms` by the admin with a valid room is 201 and returns it with its ID; by a member it is 403.
- A name outside 1 to 100 characters, or equal ignoring case to a room not deleted, is refused (422 field code, or 409 `room_name_taken`).
- A capacity outside 1 to 500 is 422.
- Opening hours that are not whole hours, have open ≥ close, or close > 24 are 422 naming the weekday; a weekday can be closed.
- `GET /v1/rooms` lists rooms not deleted, by name; `GET /v1/rooms/{id}` returns one, or 404 `room_not_found` for an unknown or deleted ID.
- The open slots of a room on a local date follow `ARCHITECTURE.md` (Hour grid), DST days included, shown by tests in a zone with DST.
