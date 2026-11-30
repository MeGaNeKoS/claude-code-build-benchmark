# Brief: E03/S01/T03 Comments

## Must

1. `POST /v1/tickets/{id}/comments` with `{"body": "..."}` from the ticket's opener or from the agent answers 201 with `id`, `ticket_id`, `author_id`, `author_role` (`"customer"` or `"agent"`), `body`, and `created_at` (RFC 3339 UTC).
2. The body is stored trimmed. A body that is empty after trimming, or longer than 5,000 Unicode scalar values after trimming, answers 400 `request_invalid` with one `errors` entry naming `body`. A JSON body that is missing, is not JSON, or lacks `body` gets the same answers as the same fault on `POST /v1/tickets`.
3. `GET /v1/tickets/{id}/comments` returns `{"items": [...], "next_cursor": <string or null>}`, oldest first, each item shaped as in Must 1. `limit` and `cursor` follow the ticket list's rules: the default is 50, the range is 1 to 100, `next_cursor` passed back returns the next page with no repeats or skips, and `next_cursor` is `null` on the last page. A bad `limit`, or a `cursor` that names no comment on this ticket, answers 400 `request_invalid` naming `limit` or `cursor`. Show the cursor case with a cursor taken from another ticket's comments. Show paging with at least 5 comments and `limit=2`.
4. A customer posting to or reading the comments of another customer's ticket gets the same 404 `not_found`, with the same `title` and `detail`, as for a ticket id that does not exist. That detail is the one `GET /v1/tickets/{id}` gives.
5. A comment sets the ticket's `updated_at` to the comment's `created_at` and leaves its `status` as it was. Show this with `GET /v1/tickets/{id}` before and after the comment.
6. A comment on a ticket whose status is `closed`, or whose status is `resolved` with `resolved_at` 7 days or more before now, answers 409 `ticket_closed` with a `detail` saying the ticket is closed and nothing on it changes. No comment is stored, and `updated_at` does not move. A comment on a `resolved` ticket inside the 7 days answers 201. Show this by editing rows in a copy of a scratch database, since no route resolves a ticket yet. Reading the comments of a closed ticket still answers 200.
7. A non UUID `{id}` answers 400 `request_invalid` naming `id`. No token, or a bad token, gets the same 401 answers as `POST /v1/tickets`.
8. A stored comment row that does not decode (unknown role, bad id, bad time) gives 500 `internal_error`, logged with the cause.
9. `GET /v1/tickets` and its paging behave exactly as before. Show this with one run of `limit=2` over 3 tickets.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "They open a ticket with a title and a description, comment on it, and see their own tickets." and "after 7 days it is closed and nothing on it changes. A change that does not make sense is refused with a clear reason." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. Write no test: the user asked for none.

`ARCHITECTURE.md` binds this task: "Lengths are counted in Unicode scalar values after trimming: ... comment 1 to 5,000.", "From the 7 day mark every write is refused, whether or not the status is stored as `closed` yet.", "Customers open, comment, and reopen. Agents take, resolve, and comment on any ticket. ... Comments are allowed on `open`, `in_progress`, and `resolved` tickets inside the window, and do not change status.", "Lists: tickets newest first, comments oldest first.", "Refusals: ... `ticket_closed` [is] 409", and "`comments` (index on ticket). Migrations are reversible up and down pairs."

### Change map

- **Responsibility.**
  - `migrations/20261130120000_comments.up.sql` and `.down.sql` (new): the `comments` table and its index.
  - `src/services/tickets/comment.rs` (new): comment values. That's `CommentId`, `CommentBody` with its length rule (`MAX_COMMENT_CHARS` 5,000), `NewComment`, `Comment`, and `StoredComment`.
  - `src/services/tickets/lifecycle.rs` (new): the 7 day window, `TICKET_WINDOW`, and the rule for whether a ticket still accepts writes. The take, resolve, reopen, and close transitions join this file in later tasks.
  - `src/services/tickets/page.rs`: `Page` becomes generic over the item's id, so comments page with the same type.
  - `src/services/tickets/service.rs`: `add_comment`, `list_comments`, and `CommentError`.
  - `src/services/tickets/store.rs`: three comment methods on `TicketStore`.
  - `src/repositories/tickets/comments.rs` (new): comment SQL, comment rows, and row decoding. `src/repositories/tickets/mod.rs` implements the trait methods by calling it.
  - `src/server/rest/paging.rs` (new, replacing `cursor.rs`): the list query shared by both lists. That's `ListQuery`, `parse_list_query`, `parse_limit`, the cursor text form, `INVALID_CURSOR_RULE`, and the unreadable query answer, moved out of `tickets.rs` and `cursor.rs`.
  - `src/server/rest/comments.rs` (new): the two comment routes, the request and response bodies, and the mapping of comment errors.
  - `src/server/rest/problem.rs`: `TICKET_CLOSED`.
  - `src/server/rest/mod.rs`: merge `comments::comment_routes()` beside `tickets::ticket_routes()`.
- **Dependency.** No new edge, and no new library or config value. tickets must not import sqlx, axum, base64, `server`, or `repositories`. `rest/comments.rs` may call `pub(super)` items of `rest/tickets.rs`.
- **Boundary.** JSON and path text become `CommentBody` and `TicketId` in rest. Rows become `Comment` in the ticket store through `StoredComment` and `Comment::from_stored`, with each column checked (`Uuid::parse_str`, `Role::parse`, RFC 3339 parse). A `CommentId` becomes cursor text in rest.
- **Seam.** `POST /v1/tickets/{id}/comments` and `GET /v1/tickets/{id}/comments` on the running binary.
- **Reuse.**
  - From `src/services/tickets/ticket.rs`: `TicketId`, `Ticket` getters, `TicketStatus`.
  - From `src/services/tickets/permissions.rs`: `may_see_ticket`. Whoever may see a ticket may comment on it, so there's no second permission function.
  - From `src/services/tickets/page.rs`: `PageSize`, `PageSize::fetch_count`.
  - From `src/services/accounts/`: `Actor`, `Role::as_str`, `Role::parse`, and `AccountId::from`.
  - From `src/pkg/clock`: `Clock::now` via `TicketDependencies.clock`.
  - From `src/repositories/tickets/mod.rs`: `unavailable`, `format_time`, `parse_time`, `parse_account_id`, and `decode_ticket`.
  - From `src/server/rest/authentication.rs`: `CurrentActor`.
  - From `src/server/rest/json_body.rs`: `rejected_body`, `invalid_fields`, `field_error`.
  - From `src/server/rest/tickets.rs`, made `pub(super)`: `TICKET_NOT_FOUND_DETAIL`, `parse_ticket_id`, `invalid_path_id`, `response_format_failed`.
  - From `problem.rs`: `AppError`, `NOT_FOUND`, `INTERNAL_ERROR`. `TICKET_CLOSED` is a product code and does not go into `ERROR_CODES`.
  - From `time`: `Duration::days`.

### Function plan

`migrations/20261130120000_comments.up.sql`
- `comments` has these columns:
  - `id TEXT PRIMARY KEY`
  - `ticket_id TEXT NOT NULL REFERENCES tickets (id)`
  - `author_id TEXT NOT NULL REFERENCES accounts (id)`
  - `author_role TEXT NOT NULL CHECK (author_role IN ('customer', 'agent'))`
  - `body TEXT NOT NULL`
  - `created_at TEXT NOT NULL`
- Index `comments_ticket_id_id` on `(ticket_id, id)`. The down file drops the index and the table.

`src/server/rest/comments.rs`
- `pub fn comment_routes() -> Router<RestState>`: `/tickets/{id}/comments` with `post(add_comment).get(list_comments)`.
- `async fn add_comment(State(state), CurrentActor(actor), path: Result<Path<String>, PathRejection>, body: Result<Json<AddCommentBody>, JsonRejection>) -> Result<(StatusCode, Json<CommentResponse>), AppError>`, in call order:
  1. Parse the path id: `invalid_path_id`, then `parse_ticket_id`.
  2. `rejected_body`.
  3. `CommentBody::parse(&body.body)`. A failure becomes `invalid_fields(vec![field_error("body", rule)])`.
  4. `state.tickets.add_comment(&actor, id, comment_body).await`, mapped by `comment_problem`.
  5. Answer 201 with `CommentResponse::try_from(&comment)`, a format failure going through `response_format_failed`.
- `async fn list_comments(State(state), CurrentActor(actor), path, query: Result<Query<ListQuery>, QueryRejection>) -> Result<Json<CommentPageBody>, AppError>`, in call order:
  1. Parse the path id.
  2. `paging::parse_list_query`.
  3. `state.tickets.list_comments(&actor, id, after.map(CommentId::from), page_size)`, mapped by `comment_problem`.
  4. `CommentPageBody::try_from(&page)`.
- `fn comment_problem(failure: CommentError) -> AppError` has four arms:
  - `NotFound` gives `AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL)`.
  - `CursorUnknown` gives `invalid_fields(vec![field_error("cursor", INVALID_CURSOR_RULE)])`.
  - `TicketClosed` gives `TICKET_CLOSED.error()`.
  - `Unavailable` logs the cause and gives `INTERNAL_ERROR`.
- `struct AddCommentBody { body: String }`.
- `struct CommentResponse { id, ticket_id, author_id, author_role, body, created_at }` with `TryFrom<&Comment>`.
- `struct CommentPageBody { items: Vec<CommentResponse>, next_cursor: Option<String> }` with `TryFrom<&Page<Comment, CommentId>>`.

`src/server/rest/paging.rs`
- `pub struct ListQuery { limit: Option<String>, cursor: Option<String> }`, deserializable.
- `pub fn parse_list_query(query: ListQuery) -> Result<(PageSize, Option<Uuid>), Vec<ProblemFieldError>>`: the current ticket version with the cursor as a `Uuid`.
- `pub fn encode_cursor(id: Uuid) -> String` and `pub fn decode_cursor(raw: &str) -> Option<Uuid>`: the current `cursor.rs` bodies over a `Uuid`.
- `pub fn query_unreadable(rejection: QueryRejection) -> AppError` and `pub const INVALID_CURSOR_RULE`.
- `rest/tickets.rs` calls these, wrapping ids with `TicketId::from` and unwrapping them with `as_uuid`. `cursor.rs` is deleted.

`src/server/rest/problem.rs`
- `pub const TICKET_CLOSED: ErrorCode` has these fields:
  - `name: "ticket_closed"`
  - `title: "Ticket is closed"`
  - `status: StatusCode::CONFLICT`
  - `problem_type: "urn:ticket-desk:problem:ticket-closed"`
  - `detail: "This ticket is closed; nothing on it changes."`

`src/services/tickets/service.rs`
- `pub async fn add_comment(&self, actor: &Actor, ticket_id: TicketId, body: CommentBody) -> Result<Comment, CommentError>`, in call order:
  1. `let ticket = self.visible_ticket(actor, ticket_id).await?;`
  2. `let now = self.clock.now();`
  3. `if !lifecycle::accepts_writes(&ticket, now) { return Err(CommentError::TicketClosed) }`
  4. `let comment = Comment::write(NewComment { id: CommentId::new_v7(), ticket_id, author_id: actor.account_id, author_role: actor.role, body, created_at: now });`
  5. `self.store.insert_comment(&comment).await?;`
  6. `Ok(comment)`
- `pub async fn list_comments(&self, actor: &Actor, ticket_id: TicketId, after: Option<CommentId>, page_size: PageSize) -> Result<Page<Comment, CommentId>, CommentError>`, in call order:
  1. `self.visible_ticket(actor, ticket_id).await?;`
  2. `if let Some(after) = after { if !self.store.has_comment(ticket_id, after).await? { return Err(CommentError::CursorUnknown) } }`
  3. `let fetched = self.store.list_comments(ticket_id, after, page_size.fetch_count()).await?;`
  4. `Ok(Page::from_fetched(fetched, page_size, Comment::id))`
- `async fn visible_ticket(&self, actor: &Actor, id: TicketId) -> Result<Ticket, CommentError>`: `find_ticket`. `None`, or `!may_see_ticket`, gives `CommentError::NotFound`.
- `pub enum CommentError { NotFound, CursorUnknown, TicketClosed, Unavailable(Box<dyn Error + Send + Sync>) }` with `From<TicketStoreError>`.
- `list_tickets` calls `Page::from_fetched(fetched, page_size, Ticket::id)`, and nothing else in it changes.

`src/services/tickets/lifecycle.rs`
- `pub const TICKET_WINDOW: Duration = Duration::days(7);`
- `pub fn accepts_writes(ticket: &Ticket, now: OffsetDateTime) -> bool`, by status:
  - `Open` and `InProgress` give `true`.
  - `Closed` gives `false`.
  - `Resolved` gives `now < resolved_at + TICKET_WINDOW`.
  - A `Resolved` ticket with no `resolved_at` gives `false`.

`src/services/tickets/comment.rs`
- `pub struct CommentId(Uuid)` with `new_v7`, `as_uuid`, and `From<Uuid>`.
- `pub struct CommentBody(String)` with `pub fn parse(raw: &str) -> Result<CommentBody, CommentBodyError>`, following the trim and count rule of `Title::parse`, and `as_str`. `CommentBodyError` has variants `Empty` and `TooLong`, with a `Display` that states the rule and never the value, plus `impl Error`.
- `pub struct NewComment` holds the six values in `add_comment` step 4. `pub struct Comment` has private fields, getters for all six, and `Comment::write(NewComment) -> Comment`.
- `pub struct StoredComment` has the six decoded fields, all public. `pub fn from_stored(stored: StoredComment) -> Comment`, called only by the ticket store.

`src/services/tickets/page.rs`
- `pub struct Page<T, Id> { pub items: Vec<T>, pub next_after: Option<Id> }`.
- `impl<T, Id> Page<T, Id> { pub fn from_fetched(fetched: Vec<T>, size: PageSize, id_of: fn(&T) -> Id) -> Page<T, Id> }` has the same body as now, with `id_of` in place of `Ticket::id`. `rest/tickets.rs` uses `Page<Ticket, TicketId>`.

`src/services/tickets/store.rs`
- `fn insert_comment(&self, comment: &Comment) -> StoreFuture<'_, Result<(), TicketStoreError>>`: one transaction that inserts the row and sets the ticket's `updated_at` to the comment's `created_at`.
- `fn has_comment(&self, ticket_id: TicketId, id: CommentId) -> StoreFuture<'_, Result<bool, TicketStoreError>>`.
- `fn list_comments(&self, ticket_id: TicketId, after: Option<CommentId>, fetch_count: u32) -> StoreFuture<'_, Result<Vec<Comment>, TicketStoreError>>`: `id` ascending, and `id > after` when one is given.

`src/repositories/tickets/comments.rs`
- The three queries, each a fixed SQL string with bound parameters. The two `list_comments` cases, with and without `after`, are two fixed strings.
- `fn decode_comment(record) -> Result<Comment, TicketStoreError>` goes through `StoredComment`. A decode failure becomes `TicketStoreError::Unavailable` with the cause, as `decode_ticket` does.

### What Breaks

- Probing for a hidden record: Must 4, and Must 3's cursor from another ticket.
- Caller input reaching a response or log: the body and query values are never echoed in a detail or a log.
- Writing to a record in a final state: Must 6.
- Partial writes: the comment row and `updated_at` commit together or not at all (`insert_comment`).
- A record written by an older version: tickets from earlier tasks still list and read (Must 9). The migration runs on a database that has the tickets migration applied.
- Unbounded responses: `PageSize` caps each page at 100.

## Report

Answer each Must by number. For each, give the request and the full response (status and body). For Must 3, give the comment ids on each page. For Musts 6 and 8, give the setup SQL as well. List the functions, types, and files added, moved, or deleted, each with its file, and any departure from the plan with its reason. Give the commit hash and `git log --show-signature -1`.
