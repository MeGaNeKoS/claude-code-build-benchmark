---
status: done
owner: implementer-repo
depends_on: [E03/S02/T01]
---

# T02 Resolve a ticket

## Done when

- `POST /v1/tickets/{id}/resolve` from an agent on an `in_progress` ticket answers 200 with the ticket `resolved` and `resolved_at` set to now.
- On an `open` or `resolved` ticket, it answers 409 `ticket_transition_refused` with a `detail` naming the current status.
- A customer resolving a ticket answers 403 `permission_required`.
