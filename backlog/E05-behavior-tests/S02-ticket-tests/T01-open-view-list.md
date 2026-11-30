---
status: done
owner: service
depends_on: [E05/S01/T03]
---

# T01 Open, view, and list tests

## Done when

- Positive tests: a customer's `POST /tickets` answers 201 with `status` `open`, `owner_id` the customer, `assignee_id`, `resolved_at`, `closed_at` null, title and description trimmed, and timestamps from the clock; title of 200 and description of 10000 characters after trimming are accepted; `GET /tickets/{id}` returns the same body; the opener's `GET /tickets` lists only their own tickets, the agent's lists every ticket, newest first; `limit` and `cursor` page through all tickets with no repeat and no gap, and `next_cursor` is null on the last page.
- Negative tests: the agent opening a ticket is 403 `permission_required`; an empty or whitespace only title or description, a title of 201 and a description of 10001 characters, a missing field, and a non string field are 400 `request_invalid` naming the field; another customer's `GET /tickets/{id}` and a missing id are both 404 `not_found` with equal bodies apart from `request_id` and `instance`; `limit` 0 and 101 and `cursor` 0 are 400 `request_invalid`; none of the refused opens creates a ticket.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
