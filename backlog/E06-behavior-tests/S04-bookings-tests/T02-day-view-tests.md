---
status: done
owner: repo-implementer
depends_on: [E06/S04/T01]
---

# T02 Day view tests

## Done when

Tests in `tests/bookings/` hold each criterion of E03/S02/T02 through `GET /rooms/{id}/days/{date}`: slots and seats taken, cancelled bookings not counted; bookers listed for the admin in booking order and absent with no email in the body for anyone else; a closed weekday empty; 25 slots with both 02:00 offsets on the fall back day and 23 with no 02:00 on the spring forward day; a booking just before local midnight and one at midnight counted on their own dates; the date and room refusals.
