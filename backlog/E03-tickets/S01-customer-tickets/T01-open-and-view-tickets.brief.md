# Brief: E03/S01/T01 Open and view tickets

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the product rules quoted here.

## Must

1. `migrations/0003_tickets.up.sql` creates `tickets` (`id INTEGER PRIMARY KEY`, `owner_id INTEGER NOT NULL` and `assignee_id INTEGER` both referencing `users(id)`, `title TEXT NOT NULL`, `description TEXT NOT NULL`, `status TEXT NOT NULL` checked to `open`, `in_progress`, `resolved`, `closed`, `created_at TEXT NOT NULL`, `updated_at TEXT NOT NULL`, `resolved_at TEXT`, `closed_at TEXT`) with an index on `(owner_id, id)`; `0003_tickets.down.sql` drops both. A database at `user_version` 2 reaches 3.
2. `POST /tickets`, `GET /tickets`, and `GET /tickets/{id}`: no `Authorization` header answers 401 `authorization_required`; a scheme other than `Bearer`, a `Bearer` with no token, an unknown token, and a token whose `expires_at` has passed (shown with a stand in clock through `build_app` in a scratch entry) answer 401 `authorization_invalid`. Every 401 carries `WWW-Authenticate: Bearer`. A token is accepted while the request time is before its `expires_at`.
3. A customer's `POST /tickets {"title", "description"}` answers 201 with exactly `id`, `title`, `description`, `status` `open`, `owner_id` (the customer's id), `assignee_id` null, `created_at`, `updated_at` (equal to `created_at`), `resolved_at` null, `closed_at` null. Title and description are stored and returned with surrounding whitespace trimmed. Timestamps are RFC 3339 UTC ending in `Z`.
4. Each answers 400 `request_invalid` with one `errors` entry naming the field (`body.title` or `body.description`): an empty title, a whitespace only title, a 201 character title (after trimming), an empty description, a 10001 character description, a missing field, a field that is not a string. 200 and 10000 characters are accepted.
5. The agent's `POST /tickets` answers 403 `permission_required` and stores nothing.
6. A customer's `GET /tickets` answers 200 with `{"tickets": [...], "next_cursor": ...}` holding only their own tickets, newest first (by id). `limit` is 1 to 100, default 50; `cursor` is the id of the last ticket of the previous page. With 3 tickets and `limit=2` the first page holds the newest 2 and `next_cursor` equal to the second one's id; that cursor gives the oldest one and `next_cursor` null. `limit=0`, `limit=101`, `limit=abc`, `cursor=abc`, and `cursor=0` answer 400 `request_invalid`.
7. The agent's `GET /tickets` lists every customer's tickets with the same paging.
8. A customer's `GET /tickets/{id}` for their own ticket answers 200 with the ticket. For another customer's ticket and for an id that does not exist, it answers 404 `not_found` with bodies identical apart from the request id. The agent's `GET /tickets/{id}` answers 200 for any ticket. A non integer id answers 400 `request_invalid`.
9. A stored ticket row whose `status` is not one of the four values raises when read, and the request answers 500.
10. A SQLite busy or I/O failure in any ticket request answers 503 `storage_unavailable`, by `is_storage_unavailable`.
11. Sign up and sign in behave as before this task (one sign up and one sign in shown).
12. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/accounts/` gains token authentication: a token to an `Actor`, or a refusal. `services/tickets/` is created and owns tickets, their fields' rules, who may open and see them, paging, the open, get, and list use cases, its errors, and its store port. `repositories/tickets/` is created and owns ticket SQL and row mapping. `repositories/accounts/sessions.py` gains session lookup. `infrastructure/database/` gains the write transaction and the timestamp column conversion, promoted from `repositories/accounts/users.py` because the tickets store needs them too; the accounts store calls them from there. `server/rest/` gains bearer token extraction, paging query parsing, the ticket routes and shapes, and the tickets error mapping.
- **Dependency**: tickets -> accounts (`Actor`, `Role`), clock; tickets store -> tickets, database; rest -> accounts, tickets. The tickets store never imports accounts, directly or through a name tickets passes along: a ticket's people are `ParticipantId`, a tickets type, and tickets converts an `Actor`'s user id into one. tickets never imports a repository or rest. rest never imports a repository or sqlite3.
- **Boundary**: `Authorization` header to a token string in rest; token to `Actor` in accounts; JSON body to `TicketTitle` and `TicketDescription` in rest through the tickets parsers; query values to `PageRequest` in rest; `NewTicket` to a row and a row to `Ticket` in the tickets store; `Ticket` and `TicketPage` to JSON in rest.
- **Seam**: `POST /tickets`, `GET /tickets`, `GET /tickets/{id}` on the process started by `python -m ticketdesk`; the stand in clock through `build_app(config, clock)`.
- **Reuse**: `ticketdesk/repositories/accounts/users.py` `format_timestamp`, `parse_timestamp`, `TIMESTAMP_FORMAT`, `in_write_transaction`, `storage_errors_as_accounts_errors` (the pattern for the tickets one); `ticketdesk/infrastructure/database/database.py` `Database.connect`, `is_storage_unavailable`; `ticketdesk/services/accounts/accounts.py` `token_digest`, `SessionToken`, `Role`, `UserId`; `ticketdesk/services/accounts/service.py` `AccountService`; `ticketdesk/server/rest/accounts/problems.py` `accounts_problem`; `ticketdesk/server/rest/problem.py` `problem_response`, `ProblemFieldError`, `RequestInvalidError`, `AuthorizationRequiredError`, `AuthorizationInvalidError`, `PermissionRequiredError`, `NotFoundError`, `StorageUnavailableError`; `ticketdesk/server/rest/request_context.py` `request_id_of`; `ticketdesk/server/rest/app.py` `create_rest_app`; `ticketdesk/composition.py` `build_app`. Libraries: FastAPI `Depends`, `Header`, `Query` with `ge` and `le`, `APIRouter`.

### Function plan

Top functions, the routes in `server/rest/tickets/routes.py`, each a plain `def` with `actor: Actor = Depends(current_actor)`:

```python
def open_ticket(body: OpenTicketRequest, actor) -> TicketResponse:      # 201
    title = parse_title(body.title)
    description = parse_description(body.description)
    ticket = tickets.open_ticket(actor, title, description)
    return ticket_response(ticket)

def list_tickets(actor, limit, cursor) -> TicketListResponse:
    page = tickets.list_tickets(actor, page_request(limit, cursor))
    return ticket_list_response(page)

def get_ticket(ticket_id: int, actor) -> TicketResponse:
    return ticket_response(tickets.get_ticket(actor, TicketId(ticket_id)))
```

In the order to fill them:

- `infrastructure/database/`: `write_transaction(database: Database) -> ContextManager[sqlite3.Connection]` opens a connection, runs `BEGIN IMMEDIATE`, commits on a normal exit, rolls back on every other exit, and closes. `format_timestamp(value: datetime) -> str` and `parse_timestamp(text: str) -> datetime` move here unchanged, with `TIMESTAMP_FORMAT`. `repositories/accounts/users.py` and `sessions.py` call these and keep no copy; `in_write_transaction` is replaced by `write_transaction`.
- `services/accounts/errors.py`: `InvalidSessionToken`. `services/accounts/accounts.py`: frozen `Actor(user_id: UserId, role: Role)`; frozen `SessionRecord(user_id, role, expires_at)`; `session_is_active(expires_at: datetime, now: datetime) -> bool` is `now < expires_at`. `services/accounts/ports.py`: `SessionStore.find_session(digest: TokenDigest) -> SessionRecord | None`. `services/accounts/service.py`: `authenticate(token_text: str) -> Actor` digests the token, finds the session, raises `InvalidSessionToken` when none or not active by the clock. `repositories/accounts/sessions.py`: `find_session`, a join of `sessions` and `users` by digest, decoding `role` as `user_from_row` does.
- `server/rest/authentication.py`: `BEARER_SCHEME = "Bearer"`. `bearer_token(authorization: str | None) -> str` raises `AuthorizationRequiredError` for none, `AuthorizationInvalidError` for any other shape than the scheme (letter case ignored), one space, and a non empty token. `current_actor_dependency(accounts: AccountService) -> Callable[..., Actor]` reads the header, calls `bearer_token`, then `accounts.authenticate`. `server/rest/accounts/problems.py` maps `InvalidSessionToken` to `AuthorizationInvalidError`.
- `services/tickets/errors.py`: `TicketsError` base; `InvalidTicketField(field: str, code: str, detail: str)` with `field` `title` or `description` and codes `title_empty`, `title_too_long`, `description_empty`, `description_too_long`; `TicketNotFound`; `TicketPermissionDenied`; `TicketsStorageUnavailable`.
- `services/tickets/tickets.py`: `TicketId = NewType("TicketId", int)`; `ParticipantId = NewType("ParticipantId", int)`, the user id of a ticket's owner or assignee, typed as `owner_id` and `assignee_id` on `NewTicket` and `Ticket`; `TicketStatus` enum `open`, `in_progress`, `resolved`, `closed`; `TicketTitle`, `TicketDescription` value types; frozen `NewTicket(owner_id, title, description, created_at)`; frozen `Ticket(id, owner_id, assignee_id, title, description, status, created_at, updated_at, resolved_at, closed_at)`; frozen `PageRequest(limit: int, cursor: TicketId | None)`; frozen `TicketPage(tickets: tuple[Ticket, ...], next_cursor: TicketId | None)`. `MAX_TITLE_LENGTH = 200`, `MAX_DESCRIPTION_LENGTH = 10000`. `parse_title(raw: str) -> TicketTitle`, `parse_description(raw: str) -> TicketDescription` trim, then raise `InvalidTicketField`.
- `services/tickets/access.py`: `participant_of(actor: Actor) -> ParticipantId`, the one conversion from an accounts user id; `may_open_ticket(actor: Actor) -> bool` (customer only); `may_see_ticket(actor: Actor, ticket: Ticket) -> bool` (agent, or the owner); `listed_owner(actor: Actor) -> ParticipantId | None` (the customer's own id; `None`, meaning every owner, for the agent). Each branch on `Role` names both values.
- `services/tickets/ports.py`: `TicketRepository` Protocol with `unit_of_work() -> ContextManager[TicketWork]`; `TicketWork` Protocol with `add_ticket(new_ticket: NewTicket) -> Ticket`, `find_ticket(ticket_id: TicketId) -> Ticket | None`, `list_tickets(owner_id: ParticipantId | None, page: PageRequest) -> TicketPage`. Failures raise `TicketsStorageUnavailable`.
- `services/tickets/service.py`: `TicketService(tickets: TicketRepository, clock: Clock)`. `open_ticket(actor, title, description) -> Ticket` raises `TicketPermissionDenied` when `may_open_ticket` is false, else adds a `NewTicket` with `created_at` from the clock in one unit of work. `get_ticket(actor, ticket_id) -> Ticket` raises `TicketNotFound` when the ticket is absent or `may_see_ticket` is false. `list_tickets(actor, page) -> TicketPage` lists for `listed_owner(actor)`. Every use case runs in one unit of work.
- `repositories/tickets/tickets.py`: `SqliteTicketRepository(database: Database)`; `unit_of_work` uses `write_transaction` and turns SQLite errors classified by `is_storage_unavailable` into `TicketsStorageUnavailable`, chained; any other propagates. `SqliteTicketWork(connection)` implements the three methods; `list_tickets` selects `limit + 1` rows with `id < cursor` when a cursor is given, newest id first, and sets `next_cursor` to the last returned id only when the extra row exists. `ticket_from_row(row) -> Ticket` decodes every column and raises on an unknown status.
- `server/rest/pagination.py`: `DEFAULT_PAGE_SIZE = 50`, `MAX_PAGE_SIZE = 100`; the `limit` and `cursor` query parameters declared with FastAPI `Query` bounds (`limit` 1 to 100, `cursor` at least 1); `page_request(limit: int, cursor: int | None) -> PageRequest`.
- `server/rest/tickets/routes.py`: `OpenTicketRequest(title: str, description: str)` strict; `TicketResponse`; `TicketListResponse(tickets, next_cursor)`; `ticket_response(ticket: Ticket) -> TicketResponse`; `ticket_list_response(page: TicketPage) -> TicketListResponse`; `tickets_router(tickets: TicketService, current_actor: Callable[..., Actor]) -> APIRouter`.
- `server/rest/tickets/problems.py`: `tickets_problem(error: Exception) -> ProblemError` mapping `InvalidTicketField` to `RequestInvalidError` with a `body.<field>` entry carrying its code, `TicketNotFound` to `NotFoundError`, `TicketPermissionDenied` to `PermissionRequiredError`, `TicketsStorageUnavailable` to `StorageUnavailableError`; an unmapped one raises.
- `server/rest/app.py`: `create_rest_app(accounts: AccountService, tickets: TicketService) -> FastAPI` includes the tickets router and registers a `TicketsError` handler answering `problem_response(tickets_problem(error), request_id)`.
- `composition.py`: build `SqliteTicketRepository(database)` and `TicketService(repository, clock)`, pass both services to `create_rest_app`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 2, 6, 8, 9. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
