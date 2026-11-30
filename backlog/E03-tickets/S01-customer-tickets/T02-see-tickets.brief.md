# Brief: E03/S01/T02 See tickets

This is fix round 1. The work in `2de5219` stays. In the lead's run, `GET /v1/tickets?limit=2&cursor=AAAAAAAAAAAAAAAAAAAAAA` answered 200 `{"items":[],"next_cursor":null}`, and `cursor=_____________________w` answered 200 with the first page. Both cursors are ones the service never issued, so the ticket's criterion "a cursor the service did not issue answers 400 `request_invalid`" was not met. Must 3 and the `list_tickets` plan below have changed. The other Musts are unchanged, and they still hold after the change.

## Must

1. `GET /v1/tickets` with a customer's token returns only tickets that customer opened; with the agent's token, every ticket. Each item has the same shape `POST /v1/tickets` returns.
2. The body is `{"items": [...], "next_cursor": <string or null>}`, newest first by ticket id (UUID v7 order). `limit` defaults to 50 and may be 1 to 100. When more tickets follow, `next_cursor` is a string; passing it back as `cursor` with the same `limit` returns the next page, with no ticket repeated or skipped across pages; on the last page `next_cursor` is `null`. Shown with at least 7 tickets and `limit=3`.
3. A `limit` that is not an integer from 1 to 100 answers 400 `request_invalid` with one `errors` entry naming `limit`. A `cursor` the service did not issue to this caller answers 400 `request_invalid` with one `errors` entry naming `cursor`. That covers text that does not decode, a well formed 16 byte value naming no ticket (shown with `AAAAAAAAAAAAAAAAAAAAAA` and `_____________________w`), and a cursor naming a ticket outside the caller's scope (shown with a customer passing a cursor that the agent's listing issued for another customer's ticket). The answer for a ticket outside the scope is identical to the answer for no ticket.
4. `GET /v1/tickets/{id}` returns the ticket (same shape) to its opener and to the agent.
5. Another customer's ticket and a ticket id that does not exist both answer 404 `not_found` with the same `title` and `detail`.
6. An `{id}` that is not a UUID answers 400 `request_invalid` naming `id`.
7. Both routes require a valid token, with the same 401 answers as `POST /v1/tickets`.
8. A stored ticket row that does not decode (unknown status, bad id, bad time) gives 500 `internal_error`, logged with the cause, never a ticket with a guessed value.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "see their own tickets. Agents see every ticket". From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one new signed commit on top of `2de5219` with a Conventional Commit subject, and do not amend. Write no test: the user asked for none.

`ARCHITECTURE.md` binds this task: "Lists: tickets newest first, comments oldest first. `limit` defaults to 50 with a maximum of 100. The cursor is opaque." and "A customer asking about another customer's ticket gets the same 404 as for one that does not exist."

### Change map

- **Responsibility.**
  - `src/services/tickets/page.rs`: `PageSize` and its rule, and `Page<T>`. Built already.
  - `src/services/tickets/permissions.rs`: `may_see_ticket` and `ticket_scope_for`. Built already.
  - `src/services/tickets/ticket.rs`: `TicketId::from(Uuid)`, `TicketScope`, `StoredTicket`, `Ticket::from_stored`. Built already.
  - `src/services/tickets/store.rs` and `src/repositories/tickets/mod.rs`: `list_tickets`, `find_ticket`, and row decoding. Built already, with no change in this round.
  - `src/services/tickets/service.rs`: `list_tickets`, `ticket_for`, and `SeeTicketError`. This round puts the rule "a cursor is accepted only when it names a ticket this actor may see" here.
  - `src/server/rest/cursor.rs`: the cursor's text form. Built already, with no change in this round.
  - `src/server/rest/tickets.rs`: the two `GET` routes. This round maps the new error variant.
- **Dependency.** No new edge, and no new library, config value, table, or column. tickets must not import sqlx, axum, base64, `server`, or `repositories`.
- **Boundary.** Unchanged. Query and path text become `PageSize`, `Option<TicketId>`, and `TicketId` in rest. Rows become `Ticket` in the ticket store.
- **Seam.** `GET /v1/tickets` and `GET /v1/tickets/{id}` on the running binary.
- **Reuse.** `TicketStore::find_ticket` and `permissions::may_see_ticket` for the cursor check; `field_error`, `invalid_fields`, and `INVALID_CURSOR_RULE` for the 400.

### Function plan (this round)

`src/services/tickets/service.rs`
- `pub async fn list_tickets(&self, actor: &Actor, after: Option<TicketId>, page_size: PageSize) -> Result<Page<Ticket>, SeeTicketError>`:
  1. `if let Some(after) = after { self.require_issued_cursor(actor, after).await? }`
  2. `let scope = permissions::ticket_scope_for(actor);`
  3. `let fetched = self.store.list_tickets(scope, after, page_size.fetch_count()).await?;`
  4. `Ok(Page::from_fetched(fetched, page_size))`
- `async fn require_issued_cursor(&self, actor: &Actor, after: TicketId) -> Result<(), SeeTicketError>`: `self.store.find_ticket(after).await?`. `None` gives `Err(SeeTicketError::CursorUnknown)`. `Some(ticket)` where `!permissions::may_see_ticket(actor, &ticket)` also gives `CursorUnknown`. Otherwise `Ok(())`. A store failure propagates as `Unavailable`.
- `SeeTicketError` gains `CursorUnknown`. No route besides `list_tickets` produces it.

`src/server/rest/tickets.rs`
- `see_ticket_problem` maps `CursorUnknown` to `invalid_fields(vec![field_error("cursor", INVALID_CURSOR_RULE)])`, the same answer that undecodable cursor text gets now.

### What Breaks

- Probing for a hidden record: Must 3 (a hidden ticket's cursor and no ticket give one answer) and Must 5.
- Caller input reaching a response or log: query and path values are never echoed in a detail.
- Unbounded responses: `PageSize` caps each page at 100.

## Report

Answer each Must by number. Give the request and the full response (status and body; for Must 2 the ids of each page). For Must 8, give the setup, the response, and the log line. For Must 3, give each of the cursors it names. List the functions and types this round added or changed, each with its file, and any departure from the plan with its reason. Give the commit hash and `git log --show-signature -1`.
