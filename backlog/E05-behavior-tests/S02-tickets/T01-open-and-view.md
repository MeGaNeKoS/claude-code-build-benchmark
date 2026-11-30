---
status: done
owner: service-implementer
depends_on: [E05/S01/T04]
---

# Open and view tests

## Done when

- Tests assert every criterion of E03/S01/T01 and E03/S01/T03: a customer opens a ticket and gets it back `open`; each field rule answers `400 request_invalid` with the field's error; the agent opening one answers `403 customers_only`.
- The owner and the agent see the ticket with its comments; another customer, a random UUID, and a non UUID id all answer `404 not_found` with the same body apart from `request_id`.
