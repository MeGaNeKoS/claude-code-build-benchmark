---
status: done
owner: repo-implementer
depends_on: [E06/S04/T05]
---

# T01 Join waitlist tests

## Done when

Tests in `tests/waitlist/` hold each criterion of E03/S03/T01 through `POST /waitlist` and `GET /me/waitlist`, with the stand-in clock: the 201 body without a position; each refusal with its code in the feature brief's order; `seats_available` again once a seat frees by cancel; two rooms in one hour allowed; my waitlist only the caller's waiting entries for slots not started, in slot order, and an entry absent from the slot start on. Two concurrent joins by one account for the same slot give one 201 and one `already_waiting`.
