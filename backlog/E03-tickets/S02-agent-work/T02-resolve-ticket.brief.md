# Brief: E03/S02/T02 Resolve

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the transition table.

## Must

1. The assigned agent's `POST /tickets/{id}/resolve` (no body) on an `in_progress` ticket answers 200 with `status` `resolved`, `resolved_at` and `updated_at` the request time, `assignee_id` unchanged.
2. Resolve on an `open` ticket and on a `resolved` ticket answers 409 `ticket_not_in_progress` with a `detail` naming the current status and saying only an in progress ticket can be resolved; the stored ticket is unchanged.
3. A customer's resolve of their own ticket answers 403 `permission_required`, whatever its status. An agent who is not the assignee of an `in_progress` ticket answers 403 `permission_required` (shown by setting `assignee_id` to another user id directly in the scratch database, since only one agent exists). Another customer's resolve answers 404 `not_found`.
4. A resolved ticket still accepts comments from the opener and the agent (201 each).
5. Take behaves as before this task (one take shown).
6. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed. Scratch files in `scratch/` are deleted before the commit.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "Agents see every ticket, take an open one, and resolve it." and "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/tickets/lifecycle.py` gains the `Resolve` row of the transition table. `services/tickets/service.py` gains the resolve use case. `server/rest/tickets/routes.py` gains the route.
- **Dependency**: no new edge.
- **Boundary**: as take.
- **Seam**: `POST /tickets/{id}/resolve` on the process started by `python -m ticketdesk`.
- **Reuse**: `transition`, `Take`, `TicketEvent`, `TicketService._change_ticket`, `participant_of`, `TicketNotInProgress`, `TicketClosed`, `TicketPermissionDenied`, `save_change`, `tickets_router`, `ticket_response`, and the refusal mappings in `tickets_problem`.

### Function plan

Top function, the route inside `tickets_router`, a plain `def`:

```python
def resolve_ticket(ticket_id: int, actor) -> TicketResponse:
    return ticket_response(tickets.resolve_ticket(actor, TicketId(ticket_id)))
```

- `services/tickets/lifecycle.py`: frozen `Resolve(actor: Actor)`, added to `TicketEvent`. In `transition`, for `Resolve`: an actor who is not an agent raises `TicketPermissionDenied`; then a status other than `in_progress` raises its refusal (`closed` raises `TicketClosed`, any other `TicketNotInProgress`); then an actor who is not the assignee raises `TicketPermissionDenied`; then it returns the ticket with `status` `resolved`, `resolved_at` `now`, `updated_at` `now`.
- `services/tickets/service.py`: `resolve_ticket(actor, ticket_id) -> Ticket` is `self._change_ticket(actor, ticket_id, Resolve(actor))`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 2, 3. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
