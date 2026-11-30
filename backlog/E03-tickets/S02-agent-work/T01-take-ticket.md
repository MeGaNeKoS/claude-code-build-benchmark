---
status: done
owner: service
depends_on: [E03/S01/T02]
---

# T01 Agent list and take

## Done when

- With tickets from two customers, the agent's `GET /tickets` lists all of them newest first, with the same pagination rules, and the agent's `GET /tickets/{id}` answers 200 for any of them.
- The agent's `POST /tickets/{id}/take` on an `open` ticket answers 200 with `status` `in_progress`, `assignee_id` the agent's id, and a later `updated_at`.
- The same take on an `in_progress` ticket answers 409 `ticket_not_open` with a detail naming the current status, and the ticket is unchanged.
- A customer's take, on their own ticket, answers 403 `permission_required`; on an id that does not exist the agent gets 404 `not_found`.
- Many takes of one `open` ticket sent at once give exactly one 200, every other one 409 `ticket_not_open`, and the stored ticket shows one assignee.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
