---
status: done
owner: service-implementer
depends_on: [E05/S03/T03]
---

# Concurrent request tests

## Done when

- Two take requests on one open ticket sent together: exactly one `200` and one `409 ticket_not_open`, and the ticket is `in_progress` with the winner as assignee.
- A resolve and a reopen, a reopen and a take, and comments and state changes sent together each end with every response consistent with one order of the requests, and the ticket's final state and comments match that order.
- Sign ups for one email sent together: exactly one `201`, the rest `409 email_taken`, and one account exists.
- Each of these repeats enough times inside its test to show the same outcome on every repetition.
