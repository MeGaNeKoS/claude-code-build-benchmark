---
status: done
owner: service
depends_on: [E03/S02/T02]
---

# T01 Status change responses disagree with the stored timestamps

## Failing case

The agent's `POST /tickets/{id}/resolve` answered `resolved_at` `2026-11-29T16:02:14.343384Z`; the stored row, and every later `GET /tickets/{id}`, hold `2026-11-29T16:02:14Z`. `POST /tickets/{id}/take` has the same fault in `updated_at`. The change routes return the ticket as computed in memory; the store keeps whole seconds.

## Done when

- The body of each take and resolve response equals the body of a `GET /tickets/{id}` made right after it, field for field.
- Every timestamp the API returns, on tickets, comments, accounts, and sessions, has whole seconds and ends in `Z`.
- Take and resolve otherwise behave as before (one of each shown).
- `ruff check .` and `mypy --strict ticketdesk` pass; the work is one signed commit.
