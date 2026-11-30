---
status: done
owner: implementer-repo
depends_on: [E03/S01/T03]
---

# T01 Take a ticket

## Done when

- `POST /v1/tickets/{id}/take` from an agent on an `open` ticket answers 200 with the ticket `in_progress`, `assigned_to` that agent, and a new `updated_at`.
- On a ticket that is `in_progress` or `resolved`, it answers 409 `ticket_transition_refused` with a `detail` naming the current status, such as "ticket is in_progress; only an open ticket can be taken".
- A customer taking a ticket answers 403 `permission_required`.
- Two takes sent at once on one open ticket: exactly one answers 200 and the other 409.
