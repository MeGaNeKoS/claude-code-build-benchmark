# Brief: E02/S01/T03 Agent seeding

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the product rules quoted here.

## Must

1. On a fresh database, startup creates one account with role `agent` from `TICKETDESK_AGENT_EMAIL` and `TICKETDESK_AGENT_PASSWORD`, the email normalized as sign up does; `POST /sessions` with them answers 201.
2. Restarting with a different `TICKETDESK_AGENT_PASSWORD` makes the new password sign in (201) and the old one answer 401 `invalid_credentials`; the `users` table still holds one agent row with the same id.
3. Restarting with the same config changes nothing a sign in can see, and adds no row.
4. An agent email that the sign up email rule refuses stops startup with exit code 1 and a stderr message naming `TICKETDESK_AGENT_EMAIL`; an agent password outside 12 to 128 characters does the same naming `TICKETDESK_AGENT_PASSWORD`. Neither message contains the password.
5. When a customer already holds the agent email (in any letter case), startup stops with exit code 1 and a stderr message naming `TICKETDESK_AGENT_EMAIL` and saying a customer account holds it; that customer's row, password hash included, is unchanged.
6. Seeding runs after migrations and before the server listens.
7. `ruff check .` and `mypy --strict ticketdesk` pass. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "One agent account is created at startup from config." and "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/accounts/` gains the agent seeding use case and the rule deciding create, reset password, or refuse. `repositories/accounts/users.py` gains lookup of a user by email and a password hash update. `composition.py` calls seeding inside `build_app` and turns its failures into `StartupError`.
- **Dependency**: no new edge. composition -> accounts already exists.
- **Boundary**: config strings to `EmailAddress` and `Password` in composition, through the accounts parsers; accounts errors to `StartupError` in composition.
- **Seam**: process start, `python -m ticketdesk`, then `POST /sessions`.
- **Reuse**: `parse_email`, `parse_password`, `InvalidEmail`, `InvalidPassword`, `Role`, `NewUser`, `User`, `UserStore`, `SqliteUserStore`, `user_from_row`, `PasswordHasher.hash`, `AccountService`, `is_storage_unavailable`, `StartupError`, `build_app`, `report_startup_error`.

### Function plan

Top function, `AccountService.ensure_agent(email: EmailAddress, password: Password) -> None`:

```python
existing = self._users.find_user(email)
action = agent_seeding_action(existing)        # raises AgentEmailHeldByCustomer
password_hash = self._hasher.hash(password)
self._apply_agent_seeding(action, email, password_hash)
```

In the order to fill them:

- `services/accounts/errors.py`: `AgentEmailHeldByCustomer`.
- `services/accounts/accounts.py`: `AgentSeedingAction`, either `CreateAgent` or `ResetAgentPassword(user_id)`. `agent_seeding_action(existing: User | None) -> AgentSeedingAction`: none gives `CreateAgent`; an agent gives `ResetAgentPassword`; a customer raises `AgentEmailHeldByCustomer`. Branching on `Role` names both values; an unknown role is an error.
- `services/accounts/ports.py`: `UserStore.find_user(email: EmailAddress) -> User | None`; `UserStore.set_password_hash(user_id: UserId, password_hash: PasswordHash) -> None`.
- `services/accounts/service.py`: `_apply_agent_seeding(action, email, password_hash) -> None` calls `add_user` with role `agent` and `created_at` from the clock, or `set_password_hash`.
- `repositories/accounts/users.py`: `find_user`, `set_password_hash`, with the same SQLite error classification as `add_user`.
- `composition.py`: `seed_agent(accounts: AccountService, config: Config) -> None`, called by `build_app` after the service is built: parses the two config values and calls `ensure_agent`. `InvalidEmail` becomes `StartupError` naming `TICKETDESK_AGENT_EMAIL`, `InvalidPassword` naming `TICKETDESK_AGENT_PASSWORD`, `AgentEmailHeldByCustomer` naming `TICKETDESK_AGENT_EMAIL`, each chained with `from`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 2, 4, 5. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
