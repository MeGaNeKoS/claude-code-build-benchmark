---
status: done
owner: repo-implementer
depends_on: [E06/S04/T04]
---

# T05 Reschedule tests

## Done when

Tests in `tests/bookings/` hold each criterion of E03/S02/T05 through `POST /bookings/{id}/reschedule`, with the stand-in clock: the 200 body keeping id and `created_at`; both day views after a move; every refusal with its code in the feature brief's order, each followed by `GET /me/bookings` showing the booking unchanged; `same_slot`; moves to another room in the same hour and to another hour in the same room; a cancelled booking refused. Races: two accounts rescheduling into the last seat of a slot at once give one 200 and one `slot_full`, with the loser's booking unchanged; a reschedule and a new booking racing for the last seat leave the slot at capacity.
