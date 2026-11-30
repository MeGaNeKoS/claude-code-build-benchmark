# Brief: E02/S02/T01 Agent from config

## Must

1. `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD` are required. Started with both on an empty database, the service creates one account with that email (normalized as sign up normalizes) and role `agent`, then listens; `POST /v1/sessions` with those values answers 201.
2. Restarted with a different `TICKET_DESK_AGENT_PASSWORD`, the new password signs in (201) and the old one answers 401 `invalid_credentials`. Restarted with the same values, the account is unchanged apart from its password hash, and no second account exists.
3. Either variable unset: the process exits 1 before listening, stderr names the variable and says it is required. Set but breaking the sign up rule for its field: exits 1 before listening, stderr names the variable and the rule (the same rule text sign up returns), never the password.
4. When the configured email belongs to a customer account, the process exits 1 before listening, and stderr names `TICKET_DESK_AGENT_EMAIL` and says the email belongs to a customer account. That customer account is unchanged.
5. `POST /v1/accounts` with `"role": "agent"` still creates a customer.
6. The agent password appears in no log line and no stderr output, on success or on any failure; `Settings` printed with `{:?}` shows it redacted.
7. A stored account whose `role` is neither `customer` nor `agent` makes the lookup fail as a store error (startup exits 1 naming the cause), never read as either role.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push." and "One agent account is created at startup from config." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. No test is written: the user asked for none.

`ARCHITECTURE.md` binds this task. Its Defaults: "Agent: one account from config, created at startup when absent. Its password is set from config on every start. Startup fails when the email belongs to a customer. No request creates an agent." Its Boundaries: config gives raw strings; app converts them to `accounts::Email` and `accounts::Password`.

### Change map

- **Responsibility.**
  - `src/infrastructure/config/mod.rs` (config): reads the two variables, both required; `Settings` gains `agent_email: String` and `agent_password: SecretText`; `SecretText` with a redacted `Debug` and `pub fn expose(&self) -> &str`; `pub const AGENT_EMAIL_VARIABLE`, `pub const AGENT_PASSWORD_VARIABLE`.
  - `src/services/accounts/agent.rs` (new): the provisioning rule as a compute function and `AgentProvisioning`.
  - `src/services/accounts/account.rs`: `Role::Agent`, `Role::parse`.
  - `src/services/accounts/store.rs`: `AccountStore` gains `find_role` and `set_password_hash`; `StoredRole`.
  - `src/services/accounts/service.rs`: `provision_agent` and `ProvisionAgentError`.
  - `src/repositories/accounts/mod.rs`: the two store methods.
  - `src/app.rs`: converts the settings, calls `provision_agent` after migrations and before binding; new `StartupError` variants.
- **Dependency.** app -> config, accounts (exist). accounts must not import config. No new edge.
- **Boundary.** Environment to `Settings` in config (strings, unvalidated). `Settings` strings to `Email` and `Password` in app, through `Email::parse` and `Password::parse`. Stored `role` text to `Role` in the account store through `Role::parse`; an unknown value gives `AccountStoreError::Unavailable`.
- **Seam.** Starting the binary, then `POST /v1/sessions` and `POST /v1/accounts`.
- **Reuse.** `read_variable` and `ConfigError::Invalid` (`src/infrastructure/config/mod.rs`); `Email::parse`, `Password::parse`, `Password::expose`, `EmailError` and `PasswordError` `Display` (`src/services/accounts/{email,password}.rs`); `AccountId::new_v7`, `AccountId::from`, `NewAccount`, `Role` (`account.rs`); `AccountStore::insert_account`, `AccountStoreError`, `StoreFuture` (`store.rs`); `PasswordHasher::hash` (`src/pkg/password/mod.rs`); `unavailable` (`src/repositories/accounts/mod.rs`); the `AccountService` construction already in `app::serve`.

### Function plan

`src/app.rs`
- `serve`, in this order: `database::apply_migrations`; build `accounts` (as now); `provision_agent_from(&accounts, settings).await?`; bind; build the router; serve.
- `async fn provision_agent_from(accounts: &AccountService, settings: &Settings) -> Result<(), StartupError>`:
  1. `let email = Email::parse(&settings.agent_email).map_err(StartupError::AgentEmail)?;`
  2. `let password = Password::parse(settings.agent_password.expose().to_owned()).map_err(StartupError::AgentPassword)?;`
  3. `accounts.provision_agent(email, password).await.map_err(StartupError::AgentProvisioning)`
- `StartupError` gains `AgentEmail(EmailError)` (`Display` `"TICKET_DESK_AGENT_EMAIL: {0}"`, from the constant), `AgentPassword(PasswordError)` (`"TICKET_DESK_AGENT_PASSWORD: {0}"`), `AgentProvisioning(ProvisionAgentError)` (`Display` of the inner error; for `BelongsToCustomer` it names `TICKET_DESK_AGENT_EMAIL`).

`src/infrastructure/config/mod.rs`
- `load_settings` reads both with `read_variable` and `require`.
- `fn require(name: &'static str, raw: Option<String>) -> Result<String, ConfigError>`: `None` gives `Invalid { variable: name, reason: "is required" }`.

`src/services/accounts/service.rs`
- `pub async fn provision_agent(&self, email: Email, password: Password) -> Result<(), ProvisionAgentError>`:
  1. `let existing = self.store.find_role(&email).await?;`
  2. `let provisioning = agent::provisioning_for(existing.as_ref().map(|stored| stored.role))?;` (customer gives `BelongsToCustomer`)
  3. `let password_hash = self.hasher.hash(password.expose()).await?;`
  4. `Create`: `self.store.insert_account(NewAccount { id: AccountId::new_v7(), email, password_hash, role: Role::Agent, created_at: self.clock.now() }).await?` and log info "agent account created" with the email.
  5. `ResetPassword`: `self.store.set_password_hash(stored.account_id, password_hash).await?` and log info "agent password set from config" with the email.
- `pub enum ProvisionAgentError { BelongsToCustomer, Unavailable(Box<dyn Error + Send + Sync>) }`; `From<AccountStoreError>` (`EmailTaken` gives `Unavailable`, because nothing else writes accounts before listening) and `From<PasswordHashError>` (both give `Unavailable`).

`src/services/accounts/agent.rs`
- `pub enum AgentProvisioning { Create, ResetPassword }`.
- `pub fn provisioning_for(existing_role: Option<Role>) -> Result<AgentProvisioning, ProvisionAgentError>`: `None` gives `Create`, `Some(Agent)` gives `ResetPassword`, `Some(Customer)` gives `BelongsToCustomer`. Every `Role` value is named in the match.

`src/services/accounts/account.rs`
- `Role { Customer, Agent }`; `as_str` gives `customer` and `agent`; `pub fn parse(raw: &str) -> Option<Role>`.

`src/services/accounts/store.rs`
- `fn find_role(&self, email: &Email) -> StoreFuture<'_, Result<Option<StoredRole>, AccountStoreError>>`
- `fn set_password_hash(&self, account_id: AccountId, password_hash: String) -> StoreFuture<'_, Result<(), AccountStoreError>>`: zero rows updated gives `Unavailable`.
- `pub struct StoredRole { pub account_id: AccountId, pub role: Role }`.

### What Breaks

- A command with missing or invalid input: Musts 3 and 4, exit 1 naming the variable.
- Interrupted midway: provisioning is one insert or one update, so nothing is half written.
- A record written by an older version: accounts rows from sign up decode (role `customer`); Must 7 covers a value no version writes.
- Secrets in output: Must 6 (`SecretText`, `Password`'s redacted `Debug`, errors that never hold the value).
- Shared state, request races: none; this runs before the listener exists.

## Report

Answer each Must by number with the command you ran, the environment you set (password values masked in the report), the exit code, stderr, and for Musts 1 and 2 the sign in responses and `SELECT email, role FROM accounts`. Must 6: the `rg` you ran over stdout and stderr for the password values. List the functions and types added, each with its file, and any departure from the plan with its reason. Commit hash and `git log --show-signature -1`.
