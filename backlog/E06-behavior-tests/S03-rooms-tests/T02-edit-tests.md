---
status: done
owner: repo-implementer
depends_on: [E06/S03/T01]
---

# T02 Edit room tests

## Done when

Tests in `tests/rooms/` hold each criterion of E03/S04/T01 through `PUT /rooms/{id}`: the 200 body and whole replacement; the create field checks, 403, 401, 404 for unknown and deleted rooms; `room_name_taken` against another room and its own name allowed; both `room_edit_strands_bookings` cases with the earliest slot in the detail, a past or cancelled booking not counting, and the room unchanged after each; a capacity increase promoting waiters in line order with the skip rule, read back through `GET /me/bookings` and the entry statuses.
