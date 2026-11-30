---
status: done
owner: service-implementer
depends_on: [E05/S03/T02]
---

# Closed tickets and housekeeping tests

## Done when

- Tests assert every criterion of E03/S03/T04: a housekeeping run after the 7 day mark shows the ticket `closed` in view and list with no request touching it; a second run changes nothing; expired sessions stop authenticating and are gone after a run while live ones still authenticate; a run that fails is logged and the next run still happens.
- On a `closed` ticket, comment, take, resolve, and reopen each answer `409 ticket_closed` (role refusals first, as E03/S03/T04 orders them), and the ticket and its comments are unchanged; view and list answer `200`.
- At or past the mark and before housekeeping, a comment, take, or resolve answers `409 ticket_closed`, stores no comment, and leaves the ticket `closed`.
- That housekeeping repeats every 60 seconds is asserted by a test marked slow, which passes when run on its own.
