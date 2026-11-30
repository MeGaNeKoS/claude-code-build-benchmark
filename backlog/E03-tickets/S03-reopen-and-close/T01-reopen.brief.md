# Brief: E03/S03/T01 Reopen

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section holds the transition table and the 7 day window.

## Must

1. The opener's `POST /tickets/{id}/reopen` (no body) on a `resolved` ticket, with the clock at `resolved_at` + 7 days minus 1 second, answers 200 with `status` `open`, `assignee_id` null, `resolved_at` null, `updated_at` the request time; the agent can then take it again (200).
2. The same reopen with the clock at exactly `resolved_at` + 7 days, and at any later time, answers 409 `ticket_closed` with a `detail` saying the reopen window ended, and the stored ticket is unchanged.
3. Reopen on an `open` and on an `in_progress` ticket answers 409 `ticket_not_resolved` with a `detail` naming the current status and saying only a resolved ticket can be reopened; the stored ticket is unchanged.
4. The agent's reopen answers 403 `permission_required`, whatever the status; another customer's reopen answers 404 `not_found`.
5. Take and resolve behave as before this task (one of each shown).
6. Musts 1 and 2 are shown with a stand in clock passed to `build_app` through a scratch entry in `scratch/`, deleted afterwards.
7. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes." and "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/tickets/lifecycle.py` gains the reopen window rule and the `Reopen` row of the transition table. `services/tickets/service.py` gains the reopen use case. `server/rest/tickets/routes.py` gains the route.
- **Dependency**: no new edge.
- **Boundary**: as take.
- **Seam**: `POST /tickets/{id}/reopen` on the process started by `python -m ticketdesk`; the stand in clock through `build_app(config, clock)`.
- **Reuse**: `transition`, `Take`, `Resolve`, `TicketEvent`, `TicketService._change_ticket`, `participant_of`, `TicketNotResolved`, `TicketClosed`, `TicketPermissionDenied`, `save_change`, `tickets_router`, `ticket_response`, `tickets_problem`, `Clock`.

### Function plan

Top function, the route inside `tickets_router`, a plain `def`:

```python
def reopen_ticket(ticket_id: int, actor) -> TicketResponse:
    return ticket_response(tickets.reopen_ticket(actor, TicketId(ticket_id)))
```

- `services/tickets/lifecycle.py`: `REOPEN_WINDOW = timedelta(days=7)`. `reopen_deadline(resolved_at: datetime) -> datetime` is `resolved_at + REOPEN_WINDOW`. `reopen_window_open(resolved_at: datetime, now: datetime) -> bool` is `now < reopen_deadline(resolved_at)`. Frozen `Reopen(actor: Actor)`, added to `TicketEvent`. In `transition`, for `Reopen`: an actor who is not a customer raises `TicketPermissionDenied`; then a status other than `resolved` raises its refusal (`closed` raises `TicketClosed`, any other `TicketNotResolved`); then an actor who is not the owner raises `TicketPermissionDenied`; then, when the window is not open, `TicketClosed` with a detail saying the reopen window ended; else it returns the ticket with `status` `open`, `assignee_id` None, `resolved_at` None, `updated_at` `now`. A `resolved` ticket with no `resolved_at` is an error, never treated as either.
- `services/tickets/service.py`: `reopen_ticket(actor, ticket_id) -> Ticket` is `self._change_ticket(actor, ticket_id, Reopen(actor))`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 1, 2, 3, 4. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
