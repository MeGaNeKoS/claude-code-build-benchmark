# Brief: E05/S02/T04 Agent provisioning tests

## Must

1. `tests/accounts/agent_provisioning_positive.rs` holds two tests: "The agent account exists from config" and "A restart sets the agent password from config".
2. `tests/accounts/agent_provisioning_negative.rs` holds two tests: "Bad agent config exits before listening", with one row per case, and "An email that belongs to a customer stops startup".
3. Every test passes with `cargo test --test accounts`, run in the foreground.
4. `cargo build`, then `cargo clippy --all-targets -- -D warnings`, pass, run in the foreground.
5. Nothing under `src/` changes, and no crate is added.

## Tests

### The agent account exists from config

Test: a fresh process on an empty database, with `TICKET_DESK_AGENT_EMAIL` set to ` Agent.One@Example.com ` and a valid `TICKET_DESK_AGENT_PASSWORD`, plus stdout and stderr captured. It observes:
- One `accounts` row with email `agent.one@example.com` and role `agent`.
- `POST /v1/sessions` with that email and password answers 201.
- The token gets 403 `permission_required` on `POST /v1/tickets`, so it is an agent's.
- After a few requests and a stop, no captured stdout or stderr line contains the agent password.

Missing:
- Without provisioning, the sign in answers 401.
- With the role wrong, the open answers 201.
- With the password logged, the last assertion fails.

### A restart sets the agent password from config

Test: start with password A, then stop. Start again on the same database with password B. It observes:
- Sign in with B answers 201.
- Sign in with A answers 401 `invalid_credentials`.
- Still one agent row, with the same `id` as before.

Missing:
- If an existing agent were left as it was, B answers 401 and A answers 201.
- If a second agent were created each start, there would be two rows.

### Bad agent config exits before listening

Test: start with these rows, each expecting exit code 1 and stderr text:
- `TICKET_DESK_AGENT_EMAIL` unset gives `TICKET_DESK_AGENT_EMAIL: is required`.
- `TICKET_DESK_AGENT_PASSWORD` unset gives `TICKET_DESK_AGENT_PASSWORD: is required`.
- email `no-at-sign` gives `TICKET_DESK_AGENT_EMAIL: email must contain exactly one @`.
- password of 11 characters gives `TICKET_DESK_AGENT_PASSWORD: password must be 12 to 128 characters`.

It also observes that stderr does not contain the password value.

Missing: a variable accepted without the sign up rules starts a server that never exits, so the exit wait fails on its limit.

### An email that belongs to a customer stops startup

Test: start, sign up `taken@example.com` as a customer, then stop. Start again on the same database with `TICKET_DESK_AGENT_EMAIL=taken@example.com`. It observes:
- Exit code 1, and stderr containing `TICKET_DESK_AGENT_EMAIL: the email belongs to a customer account`.
- The customer row is unchanged: role `customer`, same `password_hash`.

Missing: if the customer were turned into the agent or left silently, the process would start and never exit, and the row would change.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

The user's request: "Test the service the way a caller uses it, through the HTTP API with the real database: every rule, every refusal with its reason ... write no unit tests of single functions." And: "Builds, lint, and tests run in the foreground. Never run a docker command here." Also from the user: "signed commits, no push."

From the user's global `CLAUDE.md`:
- "No dashes as punctuation, anywhere: chat replies and artifacts alike."
- "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."
- "Check a file's length with `wc -l` before adding to it."
- "It holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`; its Tests section binds this task. Load `meganeko-ai-workflows:git-command` before committing. When every Must holds, make one signed commit (`test(accounts): ...`). A test that fails because the service is wrong has found a defect. Report it with its output, and do not change `src/`.

These facts come from the code as built:
- `src/infrastructure/config/mod.rs` `require` gives `<variable>: is required`.
- `src/app.rs` `StartupError` prefixes email and password rule failures with the variable name, and holds the customer message above.
- `provision_agent` creates the agent when it is absent and sets its password on every start.

### Change map

- **Responsibility.** `tests/accounts/` holds these tests. `tests/harness/` grows only where a test needs to choose the agent variables or capture output.
- **Seam.** The `ticket-desk` binary: its environment, its HTTP API, its stdout and stderr, and its database file.

## Report

Answer each Must by number. List each test function with its file. For each, confirm the Missing case holds as written, or state where it differs from the code as built. Give the full `cargo test --test accounts` output, and the result of the build and the clippy run. Give the commit hash and `git log --show-signature -1`.
