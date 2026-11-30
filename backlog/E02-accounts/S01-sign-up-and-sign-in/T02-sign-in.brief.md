# Brief: E02/S01/T02 Sign in

## Must

1. `POST /v1/sessions` with `{"email", "password"}` of a signed up account answers 201 with JSON `{"token", "expires_at"}`; `expires_at` is RFC 3339 UTC, 24 hours after issue.
2. The token is 32 bytes from the OS random source, base64url without padding (43 characters). The `sessions` row holds the SHA-256 digest of the token's bytes, base64url without padding, never the token; plus `account_id`, `created_at`, `expires_at`.
3. A wrong password, an unknown email, an email that breaks the email rule, and a password outside 12 to 128 characters all answer 401 with code `invalid_credentials`, `type` `urn:ticket-desk:problem:invalid-credentials`, the same `title` and `detail`, and `WWW-Authenticate: Bearer`. The body differs only in `request_id` and `instance`.
4. A wrong password and an unknown email take time within 50 ms of each other, averaged over 20 tries each: an unknown email verifies the password against a decoy Argon2id hash made once at startup with the same parameters.
5. A failed sign in (wrong password or unknown email; not a malformed email or password) is recorded against the normalized email. When 5 failures for one email fall within the last 15 minutes, every sign in for that email, the right password included, answers 429 with code `rate_limited`, `type` `urn:ticket-desk:problem:rate-limited`, and `Retry-After` in whole seconds, rounded up, until 15 minutes after the earliest of those 5 failures. Other emails are unaffected. A locked answer does no password check and records no failure.
6. The failure record is in memory, lost on restart, and holds no failure older than 15 minutes for more than one write after it ages out; when it tracks more than 10,000 emails, a write first removes every email whose failures are all older than 15 minutes.
7. The 4 hash limit and the 8 second wait from sign up cover sign in's password checks and decoy checks too: one shared bound, process wide. A sign in that waits more than 8 seconds answers 503 `service_busy`.
8. Signing in deletes that account's sessions whose `expires_at` has passed before it inserts the new one.
9. A body that is not JSON, lacks a field, or has a field of the wrong type answers 400 `request_invalid` with the same fixed details as sign up, from the same function. A store failure answers 500 `internal_error`, logged with its cause. The password and the token never appear in a log line; the token appears only in the 201 body.
10. The migration adding `sessions` is a reversible pair, and the `.down.sql` is run once on a scratch copy and leaves no `sessions` table.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. No test is written: the user asked for none.

`ARCHITECTURE.md` binds this task. Times in SQLite are RFC 3339 UTC text, as sign up stores them; text order is not time order when fraction digits vary, so every time comparison in SQL goes through `julianday(...)`, and comparisons in Rust are on `OffsetDateTime`.

### Change map

- **Responsibility.**
  - `src/services/accounts/session.rs` (new): `SessionToken`, its generation from a random source, its digest, `SESSION_LIFETIME` (24 h), `NewSession`, `IssuedSession`.
  - `src/services/accounts/sign_in_lockout.rs` (new): the lockout rule as a compute function, `MAX_FAILED_SIGN_INS` 5, `FAILURE_WINDOW` 15 min, and the `SignInFailures` port.
  - `src/services/accounts/store.rs`: `AccountStore` gains `find_credentials`, `delete_expired_sessions`, `insert_session`; `StoredCredentials`.
  - `src/services/accounts/service.rs`: `sign_in`, `SignInError`, and `AccountService::new` taking one `AccountDependencies` structure.
  - `src/services/accounts/account.rs`: `impl From<Uuid> for AccountId`.
  - `src/pkg/password/mod.rs`: `verify` and `verify_against_decoy` under the same permits; the decoy hash built in `new`; `MAX_WAIT_FOR_TURN` is 8 s.
  - `src/repositories/accounts/mod.rs`: the three new store methods. `src/repositories/accounts/sign_in_failures.rs` (new): `InMemorySignInFailures` implementing `SignInFailures`.
  - `src/server/rest/sessions.rs` (new): the sign in route, shapes, and `SignInError` mapping. `src/server/rest/json_body.rs` (new): `rejected_body` and its detail constants, moved from `accounts.rs`, which then calls it. `src/server/rest/problem.rs`: `INVALID_CREDENTIALS` (401) and `RATE_LIMITED` (429), not added to `ERROR_CODES`; `AppError::with_retry_after(Duration)`; `problem_response` writes `Retry-After` when set.
  - `src/app.rs`: builds `InMemorySignInFailures` and `AccountDependencies`.
  - `migrations/<timestamp>_sessions.up.sql` and `.down.sql`.
- **Dependency.** rest -> accounts; accounts -> clock, password; account store -> accounts; app -> all. No new edge. accounts must not import sqlx, axum, `server`, or `repositories`.
- **Boundary.** JSON body to `Email` and `Password` in rest; a parse failure there becomes 401, not 400 (Must 3). `SignInError` to `AppError` in rest. Stored id text to `AccountId` in the account store, checked; a row that does not decode gives `Unavailable`. Token bytes to base64url in accounts.
- **Seam.** `POST /v1/sessions` on the running binary.
- **Reuse.** `Email::parse`, `Password::parse`, `Password::expose` (`src/services/accounts/{email,password}.rs`); `AccountId`, `Role` (`account.rs`); `AccountStore`, `AccountStoreError`, `StoreFuture` (`store.rs`); `PasswordHasher::wait_for_turn` and `hash_with_argon2id` (`src/pkg/password/mod.rs`); `Clock` (`src/pkg/clock/mod.rs`); `classify_insert_error`, `unavailable` (`src/repositories/accounts/mod.rs`); `AppError`, `ErrorCode`, `INTERNAL_ERROR`, `SERVICE_BUSY`, `problem_response` (`src/server/rest/problem.rs`); `rejected_body` (`src/server/rest/accounts.rs`, moved). Libraries to add, each in `ARCHITECTURE.md`: `rand` (the OS random source), `sha2` (`Sha256`), `base64` (`URL_SAFE_NO_PAD`). `argon2`'s `PasswordVerifier` with `PasswordHash::new` for verification.

### Schema

`sessions`: `token_digest TEXT PRIMARY KEY`, `account_id TEXT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE`, `created_at TEXT NOT NULL`, `expires_at TEXT NOT NULL`; index on `account_id`. Expected size: a few sessions per account. Lookups are by `token_digest` (E03) and by `account_id` (Must 8).

### Function plan

`src/server/rest/sessions.rs`
- `pub fn session_routes() -> Router<RestState>`: `POST /sessions` to `sign_in`; nested at `/v1` beside `account_routes()` in `v1_routes`.
- `async fn sign_in(State(state): State<RestState>, body: Result<Json<SignInBody>, JsonRejection>) -> Result<(StatusCode, Json<SessionBody>), AppError>`:
  1. `let body = body.map_err(json_body::rejected_body)?;`
  2. `let (email, password) = parse_credentials(body)?;`
  3. `let issued = state.accounts.sign_in(email, password).await.map_err(sign_in_problem)?;`
  4. `Ok((StatusCode::CREATED, Json(SessionBody::try_from(&issued)?)))`
- `fn parse_credentials(body: SignInBody) -> Result<(Email, Password), AppError>`: either parse failing gives `INVALID_CREDENTIALS.error()`.
- `fn sign_in_problem(failure: SignInError) -> AppError`: `InvalidCredentials` gives `INVALID_CREDENTIALS`; `Locked { retry_after }` gives `RATE_LIMITED` with `with_retry_after(retry_after)`; `Busy` gives `SERVICE_BUSY`; `Unavailable` logs the cause at error and gives `INTERNAL_ERROR`.
- `SessionBody { token: String, expires_at: String }` with `TryFrom<&IssuedSession>`.

`src/services/accounts/service.rs`
- `pub struct AccountDependencies { pub store: Arc<dyn AccountStore>, pub failures: Arc<dyn SignInFailures>, pub hasher: PasswordHasher, pub clock: Arc<dyn Clock> }`; `AccountService::new(dependencies: AccountDependencies)`.
- `pub async fn sign_in(&self, email: Email, password: Password) -> Result<IssuedSession, SignInError>`:
  1. `let now = self.clock.now();`
  2. `let recent = self.failures.failures_since(&email, now - FAILURE_WINDOW);`
  3. `if let Some(retry_after) = sign_in_lockout::retry_after(&recent, now) { return Err(SignInError::Locked { retry_after }) }`
  4. `let credentials = self.store.find_credentials(&email).await?;`
  5. `let account_id = self.check_password(credentials, &password).await?` where `check_password` returns `Ok(Some(id))` on a match and `Ok(None)` otherwise;
  6. on `None`: `self.failures.record_failure(&email, now); return Err(SignInError::InvalidCredentials)`
  7. `let token = SessionToken::generate(&mut <OS random source>)?;`
  8. `self.store.delete_expired_sessions(account_id, now).await?;`
  9. `let session = NewSession::starting(&token, account_id, now);` then `self.store.insert_session(session).await?;`
  10. `Ok(IssuedSession { token, expires_at: session_expiry })`
- `async fn check_password(&self, credentials: Option<StoredCredentials>, password: &Password) -> Result<Option<AccountId>, SignInError>`: `Some` runs `hasher.verify`; `None` runs `hasher.verify_against_decoy` and gives `None`.
- `pub enum SignInError { InvalidCredentials, Locked { retry_after: std::time::Duration }, Busy, Unavailable(Box<dyn Error + Send + Sync>) }`, with `From<PasswordHashError>` and `From<AccountStoreError>` like `SignUpError`.

`src/services/accounts/sign_in_lockout.rs`
- `pub fn retry_after(recent_failures: &[OffsetDateTime], now: OffsetDateTime) -> Option<std::time::Duration>`: counts failures in `(now - FAILURE_WINDOW, now]`; fewer than `MAX_FAILED_SIGN_INS` gives `None`; else the earliest of the latest `MAX_FAILED_SIGN_INS` plus `FAILURE_WINDOW`, minus `now`, rounded up to whole seconds.
- `pub trait SignInFailures: Send + Sync { fn failures_since(&self, email: &Email, since: OffsetDateTime) -> Vec<OffsetDateTime>; fn record_failure(&self, email: &Email, at: OffsetDateTime); }`.

`src/services/accounts/session.rs`
- `pub struct SessionToken(String)`: `pub fn generate(random) -> Result<SessionToken, SessionTokenError>` fills `TOKEN_BYTES` (32) from the given random source and encodes; `pub fn digest(&self) -> String`; `pub fn expose(&self) -> &str`; `Debug` redacted. The parameter type is the `rand` trait for a fallible cryptographic source in the version you add.
- `pub struct NewSession { pub token_digest: String, pub account_id: AccountId, pub created_at: OffsetDateTime, pub expires_at: OffsetDateTime }` with `pub fn starting(token: &SessionToken, account_id: AccountId, now: OffsetDateTime) -> Self` using `SESSION_LIFETIME`.
- `pub struct IssuedSession { pub token: SessionToken, pub expires_at: OffsetDateTime }`.

`src/services/accounts/store.rs`
- `fn find_credentials(&self, email: &Email) -> StoreFuture<'_, Result<Option<StoredCredentials>, AccountStoreError>>`
- `fn delete_expired_sessions(&self, account_id: AccountId, now: OffsetDateTime) -> StoreFuture<'_, Result<(), AccountStoreError>>`
- `fn insert_session(&self, session: NewSession) -> StoreFuture<'_, Result<(), AccountStoreError>>`
- `pub struct StoredCredentials { pub account_id: AccountId, pub password_hash: String }`.

`src/pkg/password/mod.rs`
- `pub fn new() -> Self` also builds the decoy hash once (a fixed plaintext through `hash_with_argon2id`), stored in the struct; a failure panics at startup with a message, since the process cannot sign anyone in without it.
- `pub async fn verify(&self, plaintext: &str, phc_hash: &str) -> Result<bool, PasswordHashError>`: waits for a turn, verifies on `spawn_blocking`; a hash that does not parse gives `Failed`.
- `pub async fn verify_against_decoy(&self, plaintext: &str) -> Result<(), PasswordHashError>`: `verify` against the decoy, result discarded on purpose because the account does not exist.

`src/repositories/accounts/sign_in_failures.rs`
- `pub struct InMemorySignInFailures { failures: Mutex<HashMap<String, Vec<OffsetDateTime>>> }` with `new()`; `MAX_TRACKED_EMAILS` 10,000; the window comes from `sign_in_lockout::FAILURE_WINDOW`. The lock is never held across an `.await`. A poisoned lock is recovered with its inner value and logged at error.

### What Breaks

- Probing for a hidden record: Musts 3 and 4 (`parse_credentials`, `check_password`, `verify_against_decoy`).
- Per target bound for a caller not signed in: Must 5 (`sign_in_lockout::retry_after`, `InMemorySignInFailures`).
- Costly requests at once: Must 7 (`PasswordHasher::wait_for_turn`).
- Shared state under concurrency: the failure record's mutex.
- Unbounded growth from caller input: Must 6.
- Store race: two sign ins for one account each insert their own session; digests are unique by construction; a collision gives 500.
- Caller input and secrets in logs: Must 9.

## Report

Answer each Must by number with the requests you ran and the responses (status, headers that matter, body), or the query and its output (Musts 2, 8, 10). Must 4: the two averages. Must 5: the sequence of statuses and `Retry-After` values, and the run after the lock ends, which may use a scratch entry with a stand in clock or failure record. Must 7: how you saw at most 4 checks at once and the 503. List the functions and types added, each with its file, and any departure from the plan with its reason. Commit hash and `git log --show-signature -1`.
