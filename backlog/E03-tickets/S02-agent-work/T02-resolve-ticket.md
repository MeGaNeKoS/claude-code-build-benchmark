---
status: done
owner: service
depends_on: [E03/S02/T01]
---

# T02 Resolve

## Done when

- The assigned agent's `POST /tickets/{id}/resolve` on an `in_progress` ticket answers 200 with `status` `resolved` and `resolved_at` the request time.
- Resolve on an `open` ticket and on a `resolved` ticket answers 409 `ticket_not_in_progress` with a detail naming the current status, and the ticket is unchanged.
- A customer's resolve of their own ticket answers 403 `permission_required`.
- A resolved ticket still accepts comments from the opener and the agent.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
