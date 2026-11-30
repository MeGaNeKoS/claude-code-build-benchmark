# Brief: E03/S01/T01 Open a ticket

## Must

1. `POST /v1/tickets` with `Authorization: Bearer <token>` from a customer's sign in and `{"title", "description"}` answers 201 with JSON `{"id", "title", "description", "status": "open", "opened_by", "assigned_to": null, "created_at", "updated_at", "resolved_at": null, "closed_at": null}`; `id` and `opened_by` UUID strings, times RFC 3339 UTC, `updated_at` equal to `created_at`.
2. Title and description are stored trimmed. A title empty after trimming or over 200 characters, and a description empty after trimming or over 10,000 characters (Unicode scalar values), answer 400 `request_invalid` with one `errors` entry per bad field (`title`, `description`) whose message states the rule. A body that is not JSON, lacks a field, or has a wrong type answers 400 through the same `rejected_body` sign up uses.
3. No `Authorization` header answers 401 `authorization_required` (`type` `urn:ticket-desk:problem:authorization-required`). A header that is not `Bearer <token>`, a token that is not 43 base64url characters, a token with no session, and a token whose session's `expires_at` has passed all answer 401 `authorization_invalid` (`type` `urn:ticket-desk:problem:authorization-invalid`) with the same `detail`. Both 401s carry `WWW-Authenticate: Bearer`. The expired case is shown through a scratch entry with a stand in clock.
4. A signed in agent opening a ticket answers 403 with code `permission_required`, `type` `urn:ticket-desk:problem:permission-required`, and a `detail` saying agents do not open tickets. Nothing is stored.
5. The authentication runs before the body is decoded: a request with no token and a bad body answers 401, not 400.
6. A store failure answers 500 `internal_error`, logged with its cause; the token never appears in a log line.
7. The `tickets` migration is a reversible pair; its `.down.sql` is run once on a scratch copy and leaves no `tickets` table.

## Context

You are `implementer-repo`, the only implementer, owning the whole repository. You do not touch `backlog/`.

From the user's request: "Use the Rust toolchain installed here. Never run a docker command here. Git: init on main, signed commits, no push." and "They open a ticket with a title and a description". From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. No test is written: the user asked for none.

`ARCHITECTURE.md` binds this task. This is the first code in the `tickets`, `ticket store` modules. Times in SQLite are RFC 3339 UTC text and every time comparison in SQL goes through `julianday(...)`; comparisons in Rust are on `OffsetDateTime`.

### Change map

- **Responsibility.**
  - `src/services/accounts/actor.rs` (new): `Actor { pub account_id: AccountId, pub role: Role }`, the signed in caller every protected use case receives.
  - `src/services/accounts/session.rs`: `SessionToken::parse` (shape check) and `session_is_live` (compute).
  - `src/services/accounts/store.rs` and `src/repositories/accounts/mod.rs`: `find_session` returning `StoredSession`.
  - `src/services/accounts/service.rs`: `authenticate` and `AuthenticateError`.
  - `src/services/tickets/` (new): `ticket.rs` `TicketId`, `TicketStatus`, `Ticket`, `Ticket::open`; `title.rs` and `description.rs` the two values and their rules; `permissions.rs` `may_open_ticket`; `store.rs` the `TicketStore` port and `TicketStoreError`; `service.rs` `TicketService`, `TicketDependencies`, `open_ticket`, `OpenTicketError`; `mod.rs`.
  - `src/repositories/tickets/mod.rs` (new): `SqliteTicketStore`, row mapping.
  - `src/server/rest/authentication.rs` (new): `CurrentActor`, the extractor that turns the `Authorization` header into an `Actor`. `src/server/rest/tickets.rs` (new): the route, shapes, and error mapping. `problem.rs`: `AUTHORIZATION_REQUIRED` (401), `AUTHORIZATION_INVALID` (401), `PERMISSION_REQUIRED` (403), none added to `ERROR_CODES`. `mod.rs`: `RestState.tickets`, `ticket_routes()` merged in `v1_routes`.
  - `src/app.rs`: builds `SqliteTicketStore` and `TicketService`.
  - `migrations/<timestamp>_tickets.up.sql` and `.down.sql`; `src/lib.rs` and the layer `mod.rs` files declare the new modules.
- **Dependency.** rest -> accounts, tickets; tickets -> accounts, clock; ticket store -> tickets, accounts; app -> all. All listed in `ARCHITECTURE.md`. tickets must not import sqlx, axum, `server`, or `repositories`; the ticket store must not import the account store.
- **Boundary.** `Authorization` header text to `SessionToken` in rest (`CurrentActor`, via `SessionToken::parse`), then to `Actor` in accounts. JSON body to `Title` and `Description` in rest, through their parsers in tickets. Ticket rows to `Ticket` in the ticket store: ids, status, and times decoded and checked; a row that does not decode gives `TicketStoreError::Unavailable`. `Ticket` to JSON in rest.
- **Seam.** `POST /v1/tickets` on the running binary.
- **Reuse.** `AccountId`, `AccountId::from`, `Role`, `Role::parse`, `Role::as_str` (`src/services/accounts/account.rs`); `SessionToken`, `SessionToken::digest` (`session.rs`); `AccountStore`, `AccountStoreError`, `StoreFuture` (`store.rs`); `AccountService` (`service.rs`); `unavailable` pattern in `src/repositories/accounts/mod.rs`; `Clock` (`src/pkg/clock/mod.rs`); `AppError`, `ErrorCode`, `ProblemFieldError`, `REQUEST_INVALID`, `INTERNAL_ERROR` (`src/server/rest/problem.rs`), whose `problem_response` already sets `WWW-Authenticate: Bearer` on every 401; `json_body::rejected_body` (`src/server/rest/json_body.rs`); `uuid` v7, `time` with `Rfc3339`. axum's `FromRequestParts` for the extractor; `axum::http::header::AUTHORIZATION`.

### Schema

`tickets`: `id TEXT PRIMARY KEY`, `opened_by TEXT NOT NULL REFERENCES accounts(id)`, `assigned_to TEXT REFERENCES accounts(id)`, `title TEXT NOT NULL`, `description TEXT NOT NULL`, `status TEXT NOT NULL CHECK (status IN ('open', 'in_progress', 'resolved', 'closed'))`, `created_at TEXT NOT NULL`, `updated_at TEXT NOT NULL`, `resolved_at TEXT`, `closed_at TEXT`. Indexes: `(opened_by, id)` for a customer's list, `(status, resolved_at)` for the closing job. Expected size: tens of thousands of rows.

### Function plan

`src/server/rest/authentication.rs`
- `pub struct CurrentActor(pub Actor)`; `impl FromRequestParts<RestState> for CurrentActor` with `type Rejection = AppError`:
  1. `let header = parts.headers.get(AUTHORIZATION).ok_or_else(|| AUTHORIZATION_REQUIRED.error())?;`
  2. `let token = bearer_token(header).ok_or_else(|| AUTHORIZATION_INVALID.error())?;`
  3. `state.accounts.authenticate(&token).await.map(CurrentActor).map_err(authentication_problem)`
- `fn bearer_token(header: &HeaderValue) -> Option<SessionToken>`: the value as ASCII text, the scheme `Bearer` (case insensitive) and one space, then `SessionToken::parse` of the rest.
- `fn authentication_problem(failure: AuthenticateError) -> AppError`: `Invalid` gives `AUTHORIZATION_INVALID`; `Unavailable` logs the cause at error and gives `INTERNAL_ERROR`.

`src/server/rest/tickets.rs`
- `pub fn ticket_routes() -> Router<RestState>`: `POST /tickets` to `open_ticket`.
- `async fn open_ticket(State(state): State<RestState>, CurrentActor(actor): CurrentActor, body: Result<Json<OpenTicketBody>, JsonRejection>) -> Result<(StatusCode, Json<TicketBody>), AppError>`; the extractor order makes Must 5 hold:
  1. `let body = body.map_err(json_body::rejected_body)?;`
  2. `let (title, description) = parse_ticket_fields(body)?;`
  3. `let ticket = state.tickets.open_ticket(&actor, title, description).await.map_err(open_ticket_problem)?;`
  4. `Ok((StatusCode::CREATED, Json(TicketBody::try_from(&ticket)?)))`
- `fn parse_ticket_fields(body: OpenTicketBody) -> Result<(Title, Description), AppError>`: one `ProblemFieldError` per failed parse, using the error's `Display`; detail "The request has invalid fields." (the constant sign up uses, reused, not copied).
- `fn open_ticket_problem(failure: OpenTicketError) -> AppError`: `AgentsDoNotOpenTickets` gives `PERMISSION_REQUIRED` with a detail saying agents do not open tickets; `Unavailable` logs and gives `INTERNAL_ERROR`.
- `pub struct TicketBody` (all ten fields, optional ones as `Option<String>` serialized as `null`) with `TryFrom<&Ticket>`; later ticket routes reuse it.

`src/services/accounts/service.rs`
- `pub async fn authenticate(&self, token: &SessionToken) -> Result<Actor, AuthenticateError>`:
  1. `let session = self.store.find_session(&token.digest()).await?.ok_or(AuthenticateError::Invalid)?;`
  2. `if !session_is_live(session.expires_at, self.clock.now()) { return Err(AuthenticateError::Invalid) }`
  3. `Ok(Actor { account_id: session.account_id, role: session.role })`
- `pub enum AuthenticateError { Invalid, Unavailable(Box<dyn Error + Send + Sync>) }` with `From<AccountStoreError>` (`EmailTaken` cannot happen on a read; it gives `Unavailable`).

`src/services/accounts/session.rs`
- `pub fn parse(raw: &str) -> Option<SessionToken>`: exactly 43 characters, each from the base64url alphabet.
- `pub fn session_is_live(expires_at: OffsetDateTime, now: OffsetDateTime) -> bool`: `now < expires_at`.

`src/services/accounts/store.rs`
- `fn find_session(&self, token_digest: &str) -> StoreFuture<'_, Result<Option<StoredSession>, AccountStoreError>>`: one query joining `sessions` to `accounts` on `account_id`.
- `pub struct StoredSession { pub account_id: AccountId, pub role: Role, pub expires_at: OffsetDateTime }`.

`src/services/tickets/service.rs`
- `pub struct TicketDependencies { pub store: Arc<dyn TicketStore>, pub clock: Arc<dyn Clock> }`; `TicketService::new(dependencies: TicketDependencies)`.
- `pub async fn open_ticket(&self, actor: &Actor, title: Title, description: Description) -> Result<Ticket, OpenTicketError>`:
  1. `permissions::may_open_ticket(actor.role)?;`
  2. `let ticket = Ticket::open(TicketId::new_v7(), actor.account_id, title, description, self.clock.now());`
  3. `self.store.insert_ticket(&ticket).await?;`
  4. `Ok(ticket)`
- `pub enum OpenTicketError { AgentsDoNotOpenTickets, Unavailable(Box<dyn Error + Send + Sync>) }`.

`src/services/tickets/permissions.rs`
- `pub fn may_open_ticket(role: Role) -> Result<(), OpenTicketError>`: `Customer` gives `Ok`; `Agent` gives `AgentsDoNotOpenTickets`; every `Role` named.

`src/services/tickets/ticket.rs`
- `pub struct TicketId(Uuid)` with `new_v7`, `as_uuid`, `From<Uuid>`.
- `pub enum TicketStatus { Open, InProgress, Resolved, Closed }` with `as_str` (`open`, `in_progress`, `resolved`, `closed`) and `parse`.
- `pub struct Ticket { id: TicketId, opened_by: AccountId, assigned_to: Option<AccountId>, title: Title, description: Description, status: TicketStatus, created_at: OffsetDateTime, updated_at: OffsetDateTime, resolved_at: Option<OffsetDateTime>, closed_at: Option<OffsetDateTime> }`. Fields are private with one getter each, so only code in `services::tickets` sets them: `Ticket::open` now, the lifecycle function later. The ticket store rebuilds a `Ticket` from a row through `pub fn from_stored(stored: StoredTicket) -> Ticket`, where `StoredTicket` is a plain struct of the ten decoded fields in `ticket.rs`; nothing else constructs one.
- `INVALID_FIELDS_DETAIL` moves from `src/server/rest/accounts.rs` to `src/server/rest/json_body.rs`, and both routes use it from there.
- `pub fn open(id: TicketId, opened_by: AccountId, title: Title, description: Description, now: OffsetDateTime) -> Ticket`: status `Open`, no assignee, `created_at` and `updated_at` `now`.

`src/services/tickets/title.rs` and `description.rs`
- `Title::parse(raw: &str) -> Result<Title, TitleError>` trims, then 1 to `MAX_TITLE_CHARS` (200); `Description::parse` likewise with `MAX_DESCRIPTION_CHARS` (10,000). `as_str` on each. Error `Display` states the rule.

`src/services/tickets/store.rs`
- `pub trait TicketStore: Send + Sync { fn insert_ticket(&self, ticket: &Ticket) -> StoreFuture<'_, Result<(), TicketStoreError>>; }` reusing the `StoreFuture` alias from accounts.
- `pub enum TicketStoreError { Unavailable(Box<dyn Error + Send + Sync>) }`.

`src/repositories/tickets/mod.rs`
- `pub struct SqliteTicketStore { pool: SqlitePool }`, `new`, `insert_ticket` with one bound `INSERT`.

### What Breaks

- Probing: a malformed token, an unknown token, and an expired token give the same 401 (Must 3).
- Caller input in logs: no header value is logged; the token never is (Must 6).
- A record written by an older version: none for tickets; session rows from sign in decode.
- Store race: none for an insert with a fresh v7 id.
- Shared state: none added.

## Report

Answer each Must by number with the request and the full response (status, `WWW-Authenticate`, body), or the query and its output (Must 7). Must 3's expired case: the scratch entry and what it returned. List the functions and types added, each with its file, and any departure from the plan with its reason. Commit hash and `git log --show-signature -1`.
