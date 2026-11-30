---
status: done
owner: service
depends_on: [E03/S02/T02]
---

# T01 Reopen

## Done when

- The opener's `POST /tickets/{id}/reopen` on a `resolved` ticket, with the clock at `resolved_at` + 7 days minus 1 second, answers 200 with `status` `open`, `assignee_id` null, and `resolved_at` null; the agent can take it again.
- Reopen on an `open` and on an `in_progress` ticket answers 409 `ticket_not_resolved` with a detail naming the current status, and the ticket is unchanged.
- The agent's reopen answers 403 `permission_required`; another customer's reopen answers 404 `not_found`.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.

## Context

The clock is a parameter of `build_app`; the runs use a stand in clock through a scratch entry in a git ignored folder, deleted afterwards.
