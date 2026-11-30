---
status: done
owner: service
depends_on: [E03/S03/T01]
---

# T02 Close after the window

## Done when

- With the clock at exactly `resolved_at` + 7 days, with no request in between, the opener's and the agent's `GET /tickets/{id}` and `GET /tickets` show the ticket `status` `closed` and `closed_at` equal to `resolved_at` + 7 days.
- At that instant and after, the opener's reopen and comment, and the agent's take, resolve, and comment, each answer 409 `ticket_closed`, and the stored ticket and its comments are unchanged.
- With the clock 1 second before that instant, the same ticket still reads `resolved`.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.

## Context

The clock is a parameter of `build_app`; the runs use a stand in clock through a scratch entry in a git ignored folder, deleted afterwards.
