---
status: done
owner: implementer-repo
depends_on: [E05/S02/T03]
---

# T04 Agent provisioning tests

## Done when

- `tests/accounts/agent_provisioning_positive.rs` and `tests/accounts/agent_provisioning_negative.rs` exist, and `cargo test --test accounts` passes in the foreground.
- Tests cover every criterion of E02/S02/T01: the agent account created on an empty database and able to sign in with role `agent`; a restart with a new password where the new one signs in and the old one answers 401; each agent variable unset or invalid by the sign up rules exiting nonzero before listening with the variable and rule named; an email that belongs to a customer exiting nonzero with that reason; and no stdout or stderr line holding the agent password.
