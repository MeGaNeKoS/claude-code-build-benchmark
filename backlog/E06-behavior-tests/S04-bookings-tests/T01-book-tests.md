---
status: done
owner: repo-implementer
depends_on: [E06/S03/T03]
---

# T01 Book a slot tests

## Done when

Tests in `tests/bookings/` hold each criterion of E03/S02/T01 through `POST /bookings`, with the stand-in clock: the 201 body; each refusal with its code and in the order the feature brief sets, including the boundaries (a slot starting exactly now refused, the next hour accepted; exactly 30 calendar days ahead accepted, one hour later refused; the opening hour accepted and the closing hour refused); `invalid_field` and `invalid_request`; a cancelled booking does not take a seat or the person's hour. Races: capacity 1 with 10 concurrent requests from 10 accounts gives one 201 and nine `slot_full`; capacity 5 with 10 gives five and five; one account sending the same hour to two rooms at once gets one 201 and one `already_booked_that_hour`. DST in Europe/Berlin: both 02:00 instances of the fall back day book as separate slots; on the spring forward day the 02:00+01:00 instant books as the 03:00 slot.
