---
status: done
owner: service
depends_on: [E02/S01/T02]
---

# T03 Agent seeding

## Done when

- On a fresh database, startup creates an `agent` account from `TICKETDESK_AGENT_EMAIL` and `TICKETDESK_AGENT_PASSWORD`, and `POST /sessions` with them answers 201.
- Restarting with a different `TICKETDESK_AGENT_PASSWORD` makes the new password sign in and the old one answer 401; no second account appears.
- An agent email that fails the email rule, or an agent password outside 12 to 128 characters, stops startup nonzero naming the variable.
- When a customer already holds the agent email, startup stops nonzero with a message naming the conflict, and the customer account is unchanged.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
