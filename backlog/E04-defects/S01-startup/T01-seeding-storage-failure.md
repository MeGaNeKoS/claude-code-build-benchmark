---
status: done
owner: service
depends_on: [E02/S01/T03]
---

# T01 Storage failure during agent seeding

## Failing case

With another connection holding `BEGIN IMMEDIATE` on the database file through startup, `python -m ticketdesk` dies with a traceback from the unhandled `AccountsStorageUnavailable` raised inside `seed_agent`.

## Done when

- In that case startup exits 1 with a stderr message saying the database is unavailable and naming `TICKETDESK_DATABASE_PATH`, and prints no traceback.
- Startup with the database free behaves as before (the agent signs in).
- `ruff check .` and `mypy --strict ticketdesk` pass; the work is one signed commit.
