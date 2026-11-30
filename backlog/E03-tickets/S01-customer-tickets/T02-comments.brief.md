# Brief: E03/S01/T02 Comments

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the product rules quoted here.

## Must

1. `migrations/0004_comments.up.sql` creates `comments` (`id INTEGER PRIMARY KEY`, `ticket_id INTEGER NOT NULL` referencing `tickets(id)`, `author_id INTEGER NOT NULL` referencing `users(id)`, `body TEXT NOT NULL`, `created_at TEXT NOT NULL`) with an index on `(ticket_id, id)`; `0004_comments.down.sql` drops both. A database at `user_version` 3 reaches 4.
2. The opener's and the agent's `POST /tickets/{id}/comments {"body"}` each answer 201 with exactly `id`, `ticket_id`, `author_id` (the commenter's user id), `body` with surrounding whitespace trimmed, and `created_at` RFC 3339 UTC ending in `Z`.
3. `GET /tickets/{id}/comments` for the opener and for the agent answers 200 with `{"comments": [...], "next_cursor": ...}`, oldest first (by id), with the same `limit` rules as the ticket list (1 to 100, default 50) and `cursor` the id of the last comment of the previous page. With 3 comments and `limit=2` the first page holds the oldest 2 and `next_cursor` equal to the second one's id; that cursor gives the newest one and `next_cursor` null. `limit=0`, `limit=101`, `cursor=abc`, and `cursor=0` answer 400 `request_invalid`.
4. Another customer's `POST` and `GET` on that ticket's comments, and either on a ticket id that does not exist, answer 404 `not_found` with bodies identical apart from the request id, and store nothing.
5. An empty body, a whitespace only body, a 5001 character body (after trimming), a missing field, and a field that is not a string each answer 400 `request_invalid` with one `errors` entry naming `body.body`. 5000 characters are accepted.
6. No token answers 401 `authorization_required` with `WWW-Authenticate: Bearer` on both routes.
7. A stored comment row that does not decode raises when read, and the request answers 500. A SQLite busy or I/O failure answers 503 `storage_unavailable`.
8. Opening, listing, and getting tickets behave as before this task (one of each shown).
9. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/tickets/` gains comments: their type, the body rule, the add and list use cases, and the comment methods of its store port. `repositories/tickets/` gains comment SQL and row mapping in a new `comments.py`. `server/rest/tickets/` gains the comment routes and shapes; `server/rest/pagination.py` gains the comment page request.
- **Dependency**: no new edge. The tickets store still never imports accounts.
- **Boundary**: JSON body to `CommentBody` in rest through the tickets parser; query values to `CommentPageRequest` in rest; `NewComment` to a row and a row to `Comment` in the tickets store; `Comment` and `CommentPage` to JSON in rest.
- **Seam**: `POST /tickets/{id}/comments` and `GET /tickets/{id}/comments` on the process started by `python -m ticketdesk`.
- **Reuse**: `services/tickets/tickets.py` `checked_text`, `TicketId`, `ParticipantId`; `services/tickets/access.py` `participant_of`, `may_see_ticket`; `services/tickets/errors.py` `InvalidTicketField`, `TicketNotFound`; `services/tickets/service.py` `TicketService`; `services/tickets/ports.py` `TicketWork`, `TicketRepository`; `repositories/tickets/tickets.py` `SqliteTicketWork`, `SqliteTicketWork.find_ticket`, `storage_errors_as_tickets_errors`; `infrastructure/database/timestamps.py` `format_timestamp`, `parse_timestamp`; `server/rest/pagination.py` `PageLimit`, `PageCursor`, `DEFAULT_PAGE_SIZE`; `server/rest/tickets/routes.py` `tickets_router`, `CurrentActor`; `server/rest/tickets/problems.py` `tickets_problem`.

### Function plan

Top functions, the routes inside `tickets_router`, each a plain `def`:

```python
def add_comment(ticket_id: int, body: AddCommentRequest, actor) -> CommentResponse:   # 201
    comment_body = parse_comment_body(body.body)
    comment = tickets.add_comment(actor, TicketId(ticket_id), comment_body)
    return comment_response(comment)

def list_comments(ticket_id: int, actor, limit, cursor) -> CommentListResponse:
    page = tickets.list_comments(actor, TicketId(ticket_id), comment_page_request(limit, cursor))
    return comment_list_response(page)
```

In the order to fill them:

- `services/tickets/tickets.py`: `CommentId = NewType("CommentId", int)`; `CommentBody` value type; `MAX_COMMENT_LENGTH = 5000`; `parse_comment_body(raw: str) -> CommentBody` through `checked_text` with field `body` (codes `body_empty`, `body_too_long`); frozen `NewComment(ticket_id, author_id: ParticipantId, body, created_at)`, `Comment(id, ticket_id, author_id, body, created_at)`, `CommentPageRequest(limit: int, cursor: CommentId | None)`, `CommentPage(comments, next_cursor: CommentId | None)`.
- `services/tickets/ports.py`: `TicketWork.add_comment(new_comment: NewComment) -> Comment`; `TicketWork.list_comments(ticket_id: TicketId, page: CommentPageRequest) -> CommentPage`.
- `services/tickets/service.py`: `add_comment(actor, ticket_id, body) -> Comment` and `list_comments(actor, ticket_id, page) -> CommentPage`, each in one unit of work: find the ticket, raise `TicketNotFound` when it is absent or `may_see_ticket` is false, then add a `NewComment` with `author_id` `participant_of(actor)` and `created_at` from the clock, or list. Write the find and check once, as `_visible_ticket(work, actor, ticket_id) -> Ticket`, and make `get_ticket` call it too.
- `repositories/tickets/comments.py`: `insert_comment(connection, new_comment) -> Comment`; `select_comment_page(connection, ticket_id, page) -> CommentPage` selecting `limit + 1` rows with `id > cursor` when a cursor is given, oldest id first, and `next_cursor` the last returned id only when the extra row exists; `comment_from_row(row) -> Comment` decoding every column. `SqliteTicketWork.add_comment` and `list_comments` call these.
- `server/rest/pagination.py`: `comment_page_request(limit: int, cursor: int | None) -> CommentPageRequest`.
- `server/rest/tickets/routes.py`: `AddCommentRequest(body: str)` strict; `CommentResponse(id, ticket_id, author_id, body, created_at)`; `CommentListResponse(comments, next_cursor)`; `comment_response(comment: Comment) -> CommentResponse`; `comment_list_response(page: CommentPage) -> CommentListResponse`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 3, 4, 7. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
