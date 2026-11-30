# Brief: E03/S02/T01 Agent list and take

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the transition table this task starts to build.

## Must

1. With tickets from two customers, the agent's `GET /tickets` lists all of them newest first with the same paging, and the agent's `GET /tickets/{id}` answers 200 for any of them.
2. The agent's `POST /tickets/{id}/take` (no body) on an `open` ticket answers 200 with the ticket: `status` `in_progress`, `assignee_id` the agent's user id, `updated_at` the request time; every other field unchanged.
3. The same take on an `in_progress` ticket answers 409 `ticket_not_open` with a `detail` naming the current status and saying only an open ticket can be taken; the stored ticket is unchanged.
4. A customer's take of their own ticket answers 403 `permission_required`, whatever the ticket's status; a customer's take of another customer's ticket answers 404 `not_found`; the agent's take of an id that does not exist answers 404 `not_found`. None changes a stored ticket.
5. Twenty takes of one `open` ticket sent at once give exactly one 200 and nineteen 409 `ticket_not_open`, and the stored ticket has one assignee and `status` `in_progress`.
6. The status change is written only where the stored status is still the one the transition started from; when no row changes, the ticket is read again and the transition runs again on it, which raises the refusal for the stored status.
7. No token answers 401 with `WWW-Authenticate: Bearer`. A SQLite busy or I/O failure answers 503 `storage_unavailable`.
8. Comments and the customer ticket routes behave as before this task (one comment and one list shown).
9. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "A ticket goes open, in progress, resolved, closed." and "A change that does not make sense is refused with a clear reason." and "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/tickets/` gains the lifecycle: the ticket events and the one transition function that owns every status change, with the refusals. This task builds the `Take` row of the table; the function is the place every later row goes. `repositories/tickets/tickets.py` gains the guarded status write. `server/rest/tickets/` gains the take route and the refusal mappings.
- **Dependency**: no new edge.
- **Boundary**: the path id to `TicketId` in rest; the changed `Ticket` to a guarded `UPDATE` in the tickets store.
- **Seam**: `POST /tickets/{id}/take` on the process started by `python -m ticketdesk`.
- **Reuse**: `services/tickets/service.py` `TicketService`, its unit of work use and `_visible_ticket`; `services/tickets/access.py` `participant_of`; `services/tickets/tickets.py` `Ticket`, `TicketStatus`, `TicketId`, `ParticipantId`; `services/tickets/errors.py` `TicketsError`, `TicketPermissionDenied`, `TicketNotFound`; `repositories/tickets/tickets.py` `SqliteTicketWork`, `find_ticket`, `ticket_from_row`; `infrastructure/database/timestamps.py` `format_timestamp`; `server/rest/tickets/routes.py` `tickets_router`, `ticket_response`, `CurrentActor`; `server/rest/tickets/problems.py` `tickets_problem`; `server/rest/problem.py` `TicketNotOpenError`, `TicketNotInProgressError`, `TicketNotResolvedError`, `TicketClosedError`. Library: `dataclasses.replace`.

### Function plan

Top function, the route inside `tickets_router`, a plain `def`:

```python
def take_ticket(ticket_id: int, actor) -> TicketResponse:
    return ticket_response(tickets.take_ticket(actor, TicketId(ticket_id)))
```

`TicketService.take_ticket(actor, ticket_id) -> Ticket` is `self._change_ticket(actor, ticket_id, Take(actor))`.

`TicketService._change_ticket(actor, ticket_id, event: TicketEvent) -> Ticket`, in one unit of work:

```python
now = self._clock.now()
ticket = self._visible_ticket(work, actor, ticket_id)       # TicketNotFound
changed = transition(ticket, event, now)                    # refusal or TicketPermissionDenied
if not work.save_change(ticket, changed):
    current = self._visible_ticket(work, actor, ticket_id)
    changed = transition(current, event, now)
    work.save_change(current, changed)
return changed
```

In the order to fill them:

- `services/tickets/errors.py`: `TicketTransitionRefused(TicketsError)` base carrying the current `TicketStatus` and a detail; subclasses `TicketNotOpen`, `TicketNotInProgress`, `TicketNotResolved`, `TicketClosed`. Each detail names the current status and what the action needs, such as `ticket is in_progress; only an open ticket can be taken`.
- `services/tickets/lifecycle.py`: the frozen event `Take(actor: Actor)`, and `TicketEvent`, the union of events, which holds only `Take` until later tasks add `Resolve`, `Reopen`, and `WindowEnded`. `transition(ticket: Ticket, event: TicketEvent, now: datetime) -> Ticket` returns the changed ticket or raises. For `Take`: an actor who is not an agent raises `TicketPermissionDenied`; then a status other than `open` raises the refusal for that status (`closed` raises `TicketClosed`, any other `TicketNotOpen`); then it returns the ticket with `status` `in_progress`, `assignee_id` `participant_of(actor)`, `updated_at` `now`. Branching on the event and on `TicketStatus` names every value, and an unknown one is an error.
- `services/tickets/ports.py`: `TicketWork.save_change(before: Ticket, after: Ticket) -> bool`, true when the stored row still had `before.status` and was updated.
- `repositories/tickets/tickets.py`: `SqliteTicketWork.save_change` runs one `UPDATE tickets SET status, assignee_id, updated_at, resolved_at, closed_at WHERE id = ? AND status = ?` and returns whether one row changed.
- `server/rest/tickets/problems.py`: `TicketNotOpen` to `TicketNotOpenError`, `TicketNotInProgress` to `TicketNotInProgressError`, `TicketNotResolved` to `TicketNotResolvedError`, `TicketClosed` to `TicketClosedError`, each carrying the service error's detail.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 3, 4, 5, 6. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
