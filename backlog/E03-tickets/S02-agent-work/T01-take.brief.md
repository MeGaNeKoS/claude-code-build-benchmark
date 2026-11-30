# Brief: E03/S02/T01 Take a ticket

## Must

1. When an agent sends `POST /v1/tickets/{id}/take` (no body) on an `open` ticket, the answer is 200 with the ticket body (the shape `GET /v1/tickets/{id}` gives). The ticket has `status` `"in_progress"`, `assigned_to` set to the agent's account id, and `updated_at` set to the time of the take. The change is stored: a following `GET` shows it.
2. Take on an `in_progress` ticket, or on a `resolved` ticket inside its 7 days, answers 409 `ticket_transition_refused`. The `detail` names the current status, as `ticket is in_progress; only an open ticket can be taken` or `ticket is resolved; only an open ticket can be taken`. Show the resolved case by editing a row in a copy of a scratch database.
3. Take on a `closed` ticket, or on a `resolved` ticket 7 days or more after `resolved_at`, answers 409 `ticket_closed`, the same answer a comment gets. Show both by editing rows in a copy of a scratch database.
4. A customer taking their own ticket answers 403 `permission_required` with detail `Only an agent can take a ticket.` A customer taking another customer's ticket, or a ticket id that does not exist, gets the same 404 `not_found` that `GET /v1/tickets/{id}` gives. A refused take changes nothing stored.
5. Fire two takes on one open ticket at the same moment, from two concurrent requests with the agent's token. Exactly one answers 200 and the other 409, and the ticket ends `in_progress`. The loser's 409 is `ticket_transition_refused`, either with the status detail of Must 2 or, when it lost on the conditional write, with detail `the ticket changed while this request ran; read it again`.
6. A non UUID `{id}` answers 400 `request_invalid` naming `id`. No token, or a bad token, gets the same 401 answers as `POST /v1/tickets`.
7. Comments, the ticket list, and ticket reads behave as before. Show this with one comment `POST`, then a `GET` of that ticket's comments.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed." and "A change that does not make sense is refused with a clear reason." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. Write no test: the user asked for none.

`ARCHITECTURE.md` binds this task:
- "Lifecycle, owned by one function in `tickets`: take: an agent moves `open` to `in_progress` and is set as assignee"
- "From the 7 day mark every write is refused, whether or not the status is stored as `closed` yet."
- "Status writes are conditional updates on the status that was read, so a racing change gets 409."
- "Refusals: `ticket_transition_refused`, `reopen_window_ended`, and `ticket_closed` are 409; `permission_required` is 403"

The epic adds: "One transition function in the tickets service takes the current ticket, the action, the actor, and the current time, and returns the next ticket or a refusal with its reason." This task builds that function with its first change. Resolve, reopen, and close add their arms in later tasks, so the types below are shaped to take them.

### Change map

- **Responsibility.**
  - `src/services/tickets/lifecycle.rs`: the transition function `transition`, along with `TicketChange` and `TransitionRefusal`. `accepts_writes` stays and `transition` calls it.
  - `src/services/tickets/ticket.rs`: `Ticket::taken_by`, the field update for a take. Only `lifecycle` calls it.
  - `src/services/tickets/service.rs`: `take_ticket`, the shared `apply_change`, and `ChangeTicketError`.
  - `src/services/tickets/store.rs`: `update_ticket_status`.
  - `src/repositories/tickets/mod.rs`: the conditional `UPDATE`.
  - `src/server/rest/ticket_changes.rs` (new): the routes that change a ticket's status, with take first, and the mapping of `ChangeTicketError`. Resolve and reopen join it later.
  - `src/server/rest/problem.rs`: `TICKET_TRANSITION_REFUSED`.
  - `src/server/rest/mod.rs`: merge `ticket_changes::ticket_change_routes()`.
- **Dependency.** No new edge. tickets must not import sqlx, axum, `server`, or `repositories`.
- **Boundary.** Path text becomes `TicketId` in rest. A `Ticket` becomes a conditional row update in the ticket store.
- **Seam.** `POST /v1/tickets/{id}/take` on the running binary.
- **Reuse.**
  - From `src/services/tickets/lifecycle.rs`: `accepts_writes`.
  - From `src/services/tickets/service.rs`: `visible_ticket`, with the change given in the plan below.
  - From `src/services/tickets/ticket.rs`: `Ticket`, `TicketStatus::as_str`.
  - From `src/services/accounts/`: `Actor`, `Role`.
  - From `src/pkg/clock`: `Clock::now`.
  - From `src/repositories/tickets/mod.rs`: `format_time`, `unavailable`.
  - From `src/server/rest/authentication.rs`: `CurrentActor`.
  - From `src/server/rest/tickets.rs`: `TicketBody`, `TICKET_NOT_FOUND_DETAIL`, `parse_ticket_id`, `invalid_path_id`, `response_format_failed`.
  - From `src/server/rest/json_body.rs`: `invalid_fields`.
  - From `problem.rs`: `AppError`, `NOT_FOUND`, `PERMISSION_REQUIRED`, `TICKET_CLOSED`, `INTERNAL_ERROR`. `TICKET_TRANSITION_REFUSED` is a product code and does not go into `ERROR_CODES`.

### Function plan

`src/server/rest/ticket_changes.rs`
- `pub fn ticket_change_routes() -> Router<RestState>`: `POST /tickets/{id}/take` routes to `take_ticket`.
- `async fn take_ticket(State(state), CurrentActor(actor), path: Result<Path<String>, PathRejection>) -> Result<Json<TicketBody>, AppError>`, in call order:
  1. Parse the path id the way `get_ticket` does.
  2. `state.tickets.take_ticket(&actor, id).await`, mapped by `change_problem(failure, TAKE_WORDING)`.
  3. Answer with `TicketBody::try_from(&ticket)`, a format failure going through `response_format_failed`.
- `struct ChangeWording { only_from: &'static str, permission: &'static str }`. `const TAKE_WORDING` holds `only_from: "only an open ticket can be taken"` and `permission: "Only an agent can take a ticket."`.
- `fn change_problem(failure: ChangeTicketError, wording: ChangeWording) -> AppError` maps each failure:
  - `NotFound` gives `AppError::new(NOT_FOUND, TICKET_NOT_FOUND_DETAIL)`.
  - `Refused(TransitionRefusal::PermissionRequired)` gives `AppError::new(PERMISSION_REQUIRED, wording.permission)`.
  - `Refused(TransitionRefusal::Closed)` gives `TICKET_CLOSED.error()`.
  - `Refused(TransitionRefusal::WrongStatus { current })` gives `AppError::new(TICKET_TRANSITION_REFUSED, format!("ticket is {}; {}", current.as_str(), wording.only_from))`.
  - `Raced` gives `AppError::new(TICKET_TRANSITION_REFUSED, "the ticket changed while this request ran; read it again")`.
  - `Unavailable` logs the cause and gives `INTERNAL_ERROR`.

`src/server/rest/problem.rs`
- `pub const TICKET_TRANSITION_REFUSED: ErrorCode` has these fields:
  - `name: "ticket_transition_refused"`
  - `title: "Ticket change refused"`
  - `status: StatusCode::CONFLICT`
  - `problem_type: "urn:ticket-desk:problem:ticket-transition-refused"`
  - `detail: "This change does not apply to the ticket's current status."`

`src/services/tickets/service.rs`
- `pub async fn take_ticket(&self, actor: &Actor, id: TicketId) -> Result<Ticket, ChangeTicketError>`: `self.apply_change(actor, id, TicketChange::Take { by: *actor }).await`. If `Actor` is not `Copy`, clone it.
- `async fn apply_change(&self, actor: &Actor, id: TicketId, change: TicketChange) -> Result<Ticket, ChangeTicketError>`, in call order:
  1. `let ticket = self.visible_ticket(actor, id).await?.ok_or(ChangeTicketError::NotFound)?;`
  2. `let now = self.clock.now();`
  3. `let next = lifecycle::transition(&ticket, change, now).map_err(ChangeTicketError::Refused)?;`
  4. `if !self.store.update_ticket_status(&next, ticket.status()).await? { return Err(ChangeTicketError::Raced) }`
  5. `Ok(next)`
- `visible_ticket` becomes `async fn visible_ticket(&self, actor: &Actor, id: TicketId) -> Result<Option<Ticket>, TicketStoreError>`. It returns `None` when the ticket is missing or `!may_see_ticket`. The comment callers turn `None` into `CommentError::NotFound`, so their behavior doesn't change.
- `pub enum ChangeTicketError { NotFound, Refused(TransitionRefusal), Raced, Unavailable(Box<dyn Error + Send + Sync>) }` with `From<TicketStoreError>`.
- `add_comment` keeps its own `accepts_writes` check as built.

`src/services/tickets/lifecycle.rs`
- `pub enum TicketChange { Take { by: Actor } }`. Later tasks add `Resolve`, `Reopen`, and `Close`.
- `pub enum TransitionRefusal { PermissionRequired, Closed, WrongStatus { current: TicketStatus } }`.
- `pub fn transition(ticket: &Ticket, change: TicketChange, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal>`. For `Take { by }` the checks run in this order:
  1. `by.role` is not `Agent`, which gives `PermissionRequired`.
  2. `!accepts_writes(ticket, now)` gives `Closed`.
  3. A status other than `Open` gives `WrongStatus { current }`.
  4. Otherwise `Ok(ticket.clone().taken_by(by.account_id, now))`.

`src/services/tickets/ticket.rs`
- `pub(super) fn taken_by(self, agent: AccountId, now: OffsetDateTime) -> Ticket` sets three fields:
  - `status` to `InProgress`
  - `assigned_to` to `Some(agent)`
  - `updated_at` to `now`
- `Ticket` derives `Clone` if it does not already.

`src/services/tickets/store.rs`
- `fn update_ticket_status(&self, ticket: &Ticket, expected: TicketStatus) -> StoreFuture<'_, Result<bool, TicketStoreError>>`. It writes `status`, `assigned_to`, `updated_at`, `resolved_at`, and `closed_at` from `ticket` where `id` matches and `status` equals `expected`. It answers `true` when one row changed, `false` when none did. Resolve, reopen, and close reuse it.

`src/repositories/tickets/mod.rs`
- One fixed `UPDATE ... WHERE id = ? AND status = ?` with bound parameters, and `rows_affected() == 1` as the answer.

### What Breaks

- Lost update under concurrency: Must 5 and `update_ticket_status`.
- Writing to a record in a final state: Must 3.
- Permission versus probing: Must 4 (hidden tickets 404 before any permission answer).
- Caller input reaching a response or log: the path value is never echoed.

## Report

Answer each Must by number. For each, give the request and the full response (status and body). For Musts 2 and 3, give the setup SQL as well. For Must 5, give the command that fires the two takes at once, both responses, and the final `GET`. List the functions, types, and files added or changed, each with its file, and any departure from the plan with its reason. Give the commit hash and `git log --show-signature -1`.
