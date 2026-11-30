---
status: done
owner: service
depends_on: [E05/S02/T02]
---

# T03 Status change tests

## Done when

- Positive tests: the full walk open, take, resolve, reopen, take, resolve, then the window ends, with each response and the `GET /tickets/{id}` after it showing the status, `assignee_id`, `resolved_at`, `closed_at`, and `updated_at` the architecture document's transition table states, and each response equal to that read.
- Negative tests, each in its own row, each answering the stated status and code with a detail naming the current status, and each leaving the ticket as `GET /tickets/{id}` showed it before: take on `in_progress` and `resolved` is 409 `ticket_not_open`; resolve on `open` and `resolved` is 409 `ticket_not_in_progress`; reopen on `open` and `in_progress` is 409 `ticket_not_resolved`; take and resolve by a customer and reopen by the agent are 403 `permission_required`; take, resolve, and reopen on another customer's ticket are 404 `not_found` for that customer; each change on a missing id is 404 `not_found`.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.

## Context

The service has exactly one agent, so "resolve by an agent other than the assignee" has no caller and is not tested.
