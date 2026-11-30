---
status: done
owner: service-implementer
depends_on: [E03/S03/T02]
---

# Reopen a ticket

## Done when

- `POST /tickets/:id/reopen` with the owner's token on a `resolved` ticket within 7 days of `resolvedAt` answers `200`, `status:"open"`, `assigneeId:null`, `resolvedAt:null`; an agent can take it again.
- On an `open` or `in_progress` ticket: `409 ticket_not_resolved`, `detail` naming the current status.
- With the agent's token: `403 customers_only`. With another customer's token: `404 not_found`.
- At 7 days minus one second after `resolvedAt` it reopens; at exactly 7 days it answers `409 reopen_window_passed`, `detail` saying the 7 day window ended and when, and the ticket is now `closed` (both shown through a scratch entry with a stand-in clock).
- A random UUID: `404 not_found`. Without a valid token: `401`.
