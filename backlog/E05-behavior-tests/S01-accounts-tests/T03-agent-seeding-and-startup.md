---
status: done
owner: service
depends_on: [E05/S01/T02]
---

# T03 Agent seeding and startup tests

## Done when

- Positive tests: on a fresh database the configured agent signs in and has role `agent` (it can take a ticket a customer opened); built again over the same database with a new agent password, the new password signs in and the old one answers 401 `invalid_credentials`; built again with the same config, existing customers and tickets are still there.
- Negative tests through `python -m ticketdesk` as a child process: each required variable missing, and an invalid `TICKETDESK_PORT` and `TICKETDESK_LOG_LEVEL`, exit 2 with stderr naming the variable; an invalid agent email and a too short agent password exit 1 naming the variable; an agent email held by a customer exits 1 naming `TICKETDESK_AGENT_EMAIL`; a database held under a write lock exits 1 naming `TICKETDESK_DATABASE_PATH`; none prints a traceback.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
