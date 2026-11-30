---
status: done
owner: implementer-repo
depends_on: [E03/S02/T02]
---

# T01 Reopen a ticket

## Done when

- `POST /v1/tickets/{id}/reopen` from the opener on a `resolved` ticket less than 7 days after `resolved_at` answers 200 with the ticket `open`, `assigned_to` `null`, and `resolved_at` `null`.
- The same request 7 days or more after `resolved_at` answers 409 `reopen_window_ended` with a `detail` giving the time the window ended, shown through a scratch entry with a stand-in clock on both sides of the 7 day mark.
- On an `open` or `in_progress` ticket, it answers 409 `ticket_transition_refused` with a `detail` naming the current status.
- An agent reopening answers 403 `permission_required`; another customer gets the same 404 as for a ticket that does not exist.
- A reopened ticket can be taken and resolved again, and its new `resolved_at` starts a new 7 day window.
