---
status: done
owner: service-implementer
depends_on: [E02/S01/T02]
---

# Agent account from config

## Done when

- On a fresh database, start with `AGENT_EMAIL` and `AGENT_PASSWORD`, then `POST /auth/signin` with them returns a token, and the users table holds that email with role `agent`.
- Restart with the same config: still one agent row, sign in works.
- Restart with a different `AGENT_PASSWORD`: the new one signs in, the old one answers `401 invalid_credentials`.
- `AGENT_EMAIL` already registered as a customer: start exits nonzero with a message saying that email belongs to a customer account.
- `AGENT_PASSWORD` under 12 characters or an invalid `AGENT_EMAIL`: start exits nonzero naming the variable.
