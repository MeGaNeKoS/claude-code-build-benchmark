---
status: done
owner: service-implementer
depends_on: [E03/S02/T01]
---

# Take a ticket

## Done when

- `POST /tickets/:id/take` with the agent's token on an `open` ticket answers `200` with the ticket, `status:"in_progress"`, `assigneeId` the agent's id.
- On a ticket that is `in_progress` or `resolved`: `409 ticket_not_open`, `detail` naming the current status.
- With a customer's token, on any ticket of theirs: `403 agents_only`; on another customer's ticket: `404 not_found`.
- A random UUID: `404 not_found`. Without a valid token: `401`.
- Two take requests on one open ticket fired together with the agent's token: one `200`, one `409 ticket_not_open`.
