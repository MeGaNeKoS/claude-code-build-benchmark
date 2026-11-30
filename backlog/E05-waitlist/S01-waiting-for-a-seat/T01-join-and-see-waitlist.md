---
status: done
depends_on: [E04/S02/T02, E03/S02/T02]
---

# T01 Join and see the waitlist

## Done when

- `POST /v1/waitlist` with a room id and start for a full slot answers 201 with the entry's room id, start, end, and joined time, and no position.
- Refused: a slot with a free seat, 409 `slot_has_free_seats`; a person holding a confirmed booking for that slot start in any room, 409 `already_booked_this_hour`; a person already waiting for that room and slot, 409 `already_waitlisted`; and every slot refusal of E04/S01/T01 with its code, a deleted room answering 404 `room_not_found`.
- `GET /v1/me/waitlist` answers the caller's entries for slots that have not started, ordered by start, with no position; another person's entries never appear; an entry whose slot has started on the test clock no longer appears.
- Without a token, 401.
