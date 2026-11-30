---
status: done
owner: repo-implementer
depends_on: [E02/S01/T04]
---

# T01 Create and view rooms

## Done when

- `POST /v1/rooms` by the admin with a name, capacity, and opening hours for all seven weekdays answers 201 with the room and its id.
- `GET /v1/rooms` answers the live rooms ordered by name, and `GET /v1/rooms/{roomID}` answers one, for any signed in person; both answer 401 without a token.
- `POST /v1/rooms` by a member answers 403.
- Refused with 422 and the field named: a name empty after trimming or over 100 characters; a capacity under 1 or over 500; a weekday missing; an open hour outside 0 to 23, a close hour outside 1 to 24, or an open hour not before its close hour.
- Refused with 409 `room_name_taken`: a name equal to a live room's name ignoring case.
- `GET /v1/rooms/{roomID}` for an id that does not exist, or is not a number, answers 404 `room_not_found`.
- The opening hours rule is a table test beside its code, covering every boundary above.
