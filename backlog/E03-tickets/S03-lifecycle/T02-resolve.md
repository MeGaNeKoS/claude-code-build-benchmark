---
status: done
owner: service-implementer
depends_on: [E03/S03/T01]
---

# Resolve a ticket

## Done when

- `POST /tickets/:id/resolve` with the assignee's token on an `in_progress` ticket answers `200`, `status:"resolved"`, `resolvedAt` set to now.
- On an `open` or `resolved` ticket: `409 ticket_not_in_progress`, `detail` naming the current status.
- By an agent who is not the assignee: `403 not_assignee` (config creates one agent, so this is shown through a scratch entry that adds a second agent row).
- With a customer's token: `403 agents_only` on their own ticket, `404 not_found` on another's.
- A random UUID: `404 not_found`. Without a valid token: `401`.
