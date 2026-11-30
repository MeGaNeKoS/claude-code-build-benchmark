# Brief: E02/S01/T01 Sign up

## Must

1. `POST /v1/accounts` with `{"email": "...", "password": "..."}` answers 201 with JSON `{"id", "email", "role": "customer", "created_at"}`: `id` a UUID v7 string, `created_at` RFC 3339 UTC. The body holds no password and no hash.
2. The email is trimmed, then lowercased; signing up as ` Ann@Example.COM ` answers `"email": "ann@example.com"`.
3. Email rule, checked after trimming and lowercasing: at most 254 characters, exactly one `@`, at least one character before it and one after it. Password rule: 12 to 128 characters, counted as Unicode scalar values, not trimmed. Any field breaking its rule answers 400 `request_invalid` with one `errors` entry per bad field, `{"field": "email" | "password", "message": <the rule, in words>}`; both fields bad gives two entries.
4. A body that is not JSON, has no `Content-Type: application/json`, lacks a field, or has a field of the wrong type answers 400 `request_invalid` with a fixed `detail` per kind of rejection that says what is wrong and never echoes any part of the body: not JSON, wrong or missing content type, missing field or wrong type. A body over 64 KiB still answers 413. Unknown fields, `role` included, are ignored: the account is still a customer.
5. Signing up with an email that already has an account, in any letter case, answers 409 with code `email_taken`, `type` `urn:ticket-desk:problem:email-taken`, and a `detail` saying the email already has an account. Two sign ups for one new email sent at once: exactly one 201 and one 409.
6. The stored row's `password_hash` starts with `$argon2id$`; `email` is the normalized email; `role` is `customer`.
7. No more than 4 password hashes run at once, process wide; a sign up that waits more than 8 seconds for its turn answers 503 with code `service_busy`, `type` `urn:ticket-desk:problem:service-busy`. Hashing does not run on the async worker threads.
8. A store failure other than the email constraint answers 500 `internal_error` and is logged at error with its cause. The password never appears in a log line or a response.
9. The migration adding `accounts` is a reversible pair (`.up.sql` and `.down.sql`), and a database created before this task (with only `_sqlx_migrations`) gets the table on the next start. The `.down.sql` is run once against a scratch copy and leaves no `accounts` table.
10. In `ARCHITECTURE.md`, the Defaults sentence `At most 4 hashes run at once; a caller waiting more than 10 seconds gets 503.` becomes `At most 4 hashes run at once; a caller waiting more than 8 seconds for its turn gets 503 \`service_busy\`, before the 10 second request timeout.` No other line changes. The user approved this change.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. No test is written: the user asked for none.

`ARCHITECTURE.md` binds this task: modules, dependency lines, Libraries.

### Change map

- **Responsibility.**
  - `src/pkg/clock/mod.rs` (clock): `pub trait Clock: Send + Sync { fn now(&self) -> OffsetDateTime; }` and `pub struct SystemClock` giving UTC now.
  - `src/pkg/password/mod.rs` (password): `PasswordHasher`, Argon2id hashing with the `argon2` crate's default parameters, the concurrency bound, and `PasswordHashError`. No product knowledge.
  - `src/services/accounts/` (accounts): `email.rs` `Email` and its rule; `password.rs` `Password` and its rule; `account.rs` `AccountId`, `Role`, `Account`, `NewAccount`; `store.rs` the `AccountStore` port and `AccountStoreError`; `service.rs` `AccountService` and `SignUpError`; `mod.rs` declares them.
  - `src/repositories/accounts/mod.rs` (account store): `SqliteAccountStore` implementing `AccountStore`, rows to and from domain values.
  - `src/server/rest/accounts.rs` (rest): the sign up route, its request and response shapes, and the mapping of `SignUpError` to `AppError`. `src/server/rest/problem.rs` gains `EMAIL_TAKEN` (409) and `SERVICE_BUSY` (503) constants; they are not added to `ERROR_CODES`, which stays the table for bare statuses.
  - `src/server/rest/mod.rs`: `RestState` and `v1_routes(state: RestState) -> Router`.
  - `src/app.rs`: builds `SystemClock`, `PasswordHasher`, `SqliteAccountStore`, `AccountService`, `RestState`, and passes the state to `v1_routes`.
  - `migrations/<timestamp>_accounts.up.sql` and `.down.sql`.
  - `src/lib.rs`: adds `pub mod pkg; pub mod repositories; pub mod services;`.
- **Dependency.** rest -> accounts; accounts -> clock, password; account store -> accounts; app -> all of these. Allowed by `ARCHITECTURE.md`. The account store must not import rest; accounts must not import sqlx, axum, or anything in `server` or `repositories`.
- **Boundary.** JSON body to `Email` and `Password` in rest, by calling their parsers in accounts. `SignUpError` to `AppError` in rest. Row to `Account` in the account store, with the stored email and role decoded and checked, never trusted. `AccountId` stored as hyphenated UUID text, times as RFC 3339 UTC text, role as `customer` or `agent`.
- **Seam.** `POST /v1/accounts` on the running binary.
- **Reuse.** `rest::problem::{AppError, ErrorCode, ProblemFieldError, REQUEST_INVALID, INTERNAL_ERROR}` (`src/server/rest/problem.rs`), `AppError::new`, `AppError::with_field_errors`, `ErrorCode::error`; `rest::build_router` and the layers in `src/server/rest/mod.rs`; `database::open_database` (`src/infrastructure/database/mod.rs`). Libraries to add, each in `ARCHITECTURE.md`: `argon2` (its `PasswordHasher` trait, `SaltString` generated from the OS random source the crate re-exports), `time` (`OffsetDateTime`, `format_description::well_known::Rfc3339`), `uuid` (`v7`). `tokio::sync::Semaphore` with `tokio::time::timeout` for the bound, `tokio::task::spawn_blocking` for the hash. `axum::extract::rejection::JsonRejection` for Must 4. SQLite reports a unique violation through `sqlx::Error::Database` with `is_unique_violation()`.

### Schema

`accounts`: `id TEXT PRIMARY KEY`, `email TEXT NOT NULL UNIQUE`, `password_hash TEXT NOT NULL`, `role TEXT NOT NULL CHECK (role IN ('customer', 'agent'))`, `created_at TEXT NOT NULL`. Expected size: thousands of rows; the unique index on `email` serves every lookup. The down migration drops the table.

### Function plan

`src/server/rest/accounts.rs`
- `pub fn account_routes() -> Router<RestState>`: `POST /accounts` to `sign_up`.
- `async fn sign_up(State(state): State<RestState>, body: Result<Json<SignUpBody>, JsonRejection>) -> Result<(StatusCode, Json<AccountBody>), AppError>`:
  1. `let body = body.map_err(rejected_body)?;`
  2. `let (email, password) = parse_sign_up(body)?;`
  3. `let account = state.accounts.sign_up(email, password).await.map_err(sign_up_problem)?;`
  4. `Ok((StatusCode::CREATED, Json(AccountBody::from(&account))))`
- `#[derive(Deserialize)] struct SignUpBody { email: String, password: String }`.
- `#[derive(Serialize)] struct AccountBody { id: String, email: String, role: &'static str, created_at: String }` with `impl From<&Account>`; `created_at` formatted RFC 3339.
- `fn rejected_body(rejection: JsonRejection) -> AppError`: a body over the limit gives `PAYLOAD_TOO_LARGE`; every other rejection gives `REQUEST_INVALID` with a fixed detail constant for its kind (`JsonSyntaxError`, `MissingJsonContentType`, `JsonDataError`, and one for any other kind). The rejection's own text is never used, since serde's messages echo values.
- `fn parse_sign_up(body: SignUpBody) -> Result<(Email, Password), AppError>`: calls `Email::parse` and `Password::parse`, collects a `ProblemFieldError` for each `Err` using the error's `Display`, and returns `REQUEST_INVALID` with those field errors and detail "The request has invalid fields." when any failed.
- `fn sign_up_problem(error: SignUpError) -> AppError`: `EmailTaken` gives `EMAIL_TAKEN`; `Busy` gives `SERVICE_BUSY`; `Unavailable` logs the cause at error and gives `INTERNAL_ERROR`.

`src/server/rest/mod.rs`
- `#[derive(Clone)] pub struct RestState { pub accounts: Arc<AccountService> }`.
- `pub fn v1_routes(state: RestState) -> Router`: nests `account_routes()` at `/v1` and applies the state.

`src/services/accounts/email.rs`
- `pub struct Email(String)` with `pub fn parse(raw: &str) -> Result<Email, EmailError>` and `pub fn as_str(&self) -> &str`. `MAX_EMAIL_CHARS` 254.
- `pub enum EmailError` with one variant per broken rule; `Display` states the rule (for example "email must contain exactly one @ with text on both sides").

`src/services/accounts/password.rs`
- `pub struct Password(String)` with `pub fn parse(raw: String) -> Result<Password, PasswordError>` and `pub fn expose(&self) -> &str`. `Debug` prints a fixed redaction, never the value; no `Display`, no `Serialize`. `MIN_PASSWORD_CHARS` 12, `MAX_PASSWORD_CHARS` 128.
- `pub enum PasswordError { TooShort, TooLong }`; `Display` states the rule with both limits.

`src/services/accounts/account.rs`
- `pub struct AccountId(Uuid)` with `pub fn new_v7() -> Self`, `pub fn as_uuid(&self) -> Uuid`, `From<Uuid>`.
- `pub enum Role { Customer, Agent }` with `pub fn as_str(self) -> &'static str` and `pub fn parse(raw: &str) -> Option<Role>`.
- `pub struct Account { pub id: AccountId, pub email: Email, pub role: Role, pub created_at: OffsetDateTime }`.
- `pub struct NewAccount { pub id: AccountId, pub email: Email, pub password_hash: String, pub role: Role, pub created_at: OffsetDateTime }`.

`src/services/accounts/store.rs`
- `#[async_trait]` is not used; the trait uses native `async fn` in traits only if it can be held as `Arc<dyn AccountStore>`. If it cannot, return `Pin<Box<dyn Future<Output = ...> + Send + '_>>` from the trait method. Choose whichever builds; report which.
- `pub trait AccountStore: Send + Sync { insert_account(&self, account: NewAccount) -> Result<Account, AccountStoreError> }`.
- `pub enum AccountStoreError { EmailTaken, Unavailable(Box<dyn Error + Send + Sync>) }`.

`src/services/accounts/service.rs`
- `pub struct AccountService { store: Arc<dyn AccountStore>, hasher: PasswordHasher, clock: Arc<dyn Clock> }` with `pub fn new(...)`.
- `pub async fn sign_up(&self, email: Email, password: Password) -> Result<Account, SignUpError>`:
  1. `let password_hash = self.hasher.hash(password.expose()).await?;` (`PasswordHashError::Busy` gives `SignUpError::Busy`; `Failed` gives `Unavailable`)
  2. `let account = NewAccount { id: AccountId::new_v7(), email, password_hash, role: Role::Customer, created_at: self.clock.now() };`
  3. `self.store.insert_account(account).await` (`EmailTaken` gives `SignUpError::EmailTaken`; `Unavailable` gives `SignUpError::Unavailable`)
- `pub enum SignUpError { EmailTaken, Busy, Unavailable(Box<dyn Error + Send + Sync>) }`.

`src/pkg/password/mod.rs`
- `#[derive(Clone)] pub struct PasswordHasher { permits: Arc<Semaphore> }`; `pub fn new() -> Self` with `MAX_CONCURRENT_HASHES` 4.
- `pub async fn hash(&self, plaintext: &str) -> Result<String, PasswordHashError>`:
  1. `let permit = self.wait_for_turn().await?;`
  2. run `hash_with_argon2id(plaintext.to_owned())` on `spawn_blocking` holding the permit; a join error gives `Failed`.
- `async fn wait_for_turn(&self) -> Result<OwnedSemaphorePermit, PasswordHashError>`: waits at most `MAX_WAIT_FOR_TURN` 8 s, so the busy answer comes before the 10 s request timeout, else `Busy`.
- `fn hash_with_argon2id(plaintext: String) -> Result<String, PasswordHashError>`: PHC string; failure gives `Failed`.
- `pub enum PasswordHashError { Busy, Failed(String) }`. The plaintext is never in an error.

`src/repositories/accounts/mod.rs`
- `pub struct SqliteAccountStore { pool: SqlitePool }` with `pub fn new(pool: SqlitePool) -> Self`.
- `impl AccountStore`: `insert_account` runs one `INSERT` with bound parameters and returns the `Account` it wrote; a unique violation gives `EmailTaken`; any other error gives `Unavailable`.

`src/app.rs`
- In `serve`, before building the router: `let accounts = Arc::new(AccountService::new(Arc::new(SqliteAccountStore::new(pool.clone())), PasswordHasher::new(), Arc::new(SystemClock)));` then `rest::build_router(rest::v1_routes(RestState { accounts }))`.

### What Breaks

- Costly requests at once: Must 7, owned by `PasswordHasher::wait_for_turn`.
- Store race on one email: Must 5, decided by the unique constraint in `SqliteAccountStore::insert_account`, never by a read first.
- Caller input in responses and logs: no rejection text reaches a response (`rejected_body`); the password never logged (Must 8, `Password`'s `Debug`).
- Work started alongside its caller: the `spawn_blocking` hash; a panic in it gives `Failed`, then 500.
- Probing for a hidden record: sign up reveals whether an email has an account; this is the approved default in `ARCHITECTURE.md`.
- A record written by an older version: none exists yet.

## Report

Answer each Must by number with the request you ran and the full response (status, `Content-Type`, body), or the query and its output (Must 6, 9). For Must 5's race and Must 7, say how you sent the requests at once and what came back; Must 7's 503 may be shown through a scratch entry in an excluded folder that lowers nothing in production code. Name which trait form you used in `store.rs`. List the functions and types you added, each with its file, and any departure from the plan with its reason. Give the commit hash and `git log --show-signature -1`.
