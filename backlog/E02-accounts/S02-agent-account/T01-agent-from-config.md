---
status: done
owner: implementer-repo
depends_on: [E02/S01/T02]
---

# T01 Agent from config

## Done when

- Started with `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD` on an empty database, the service creates an account with role `agent`, and signing in with those values answers 201.
- Restarted with a different `TICKET_DESK_AGENT_PASSWORD`, the new password signs in and the old one answers 401.
- Either variable unset or invalid by the sign up rules, the process exits nonzero before listening and the message names the variable and the rule.
- When the configured email belongs to a customer account, the process exits nonzero before listening and the message says that email belongs to a customer.
- `POST /v1/accounts` with a `role` field still creates a customer.
- The agent password never appears in a log line.
