# S02 Agent account

As an operator, I set the agent's email and password in config, and the service makes sure that agent account exists every time it starts.

## Acceptance criteria

- After startup, the configured agent signs in with the configured password and has role `agent`.
- The config password is the agent's password after every start.
- No request creates an agent account.
