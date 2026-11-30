# Brief: E03/S03/T02 Close after the window

Read this whole file. `ARCHITECTURE.md` is the approved architecture document; its Defaults section says how closing works: "Before any ticket read or write, the tickets service closes every resolved ticket whose window has ended, in the same transaction, using the request time from the clock. So every read at or after the instant shows `closed` and every write is refused, with no background job."

## Must

1. `migrations/0005_ticket_resolution_index.up.sql` adds an index on `tickets(status, resolved_at)`; the down file drops it. A database at `user_version` 4 reaches 5.
2. With the clock at exactly `resolved_at` + 7 days and no request in between, the opener's and the agent's `GET /tickets/{id}` and `GET /tickets` show the ticket with `status` `closed`, `closed_at` equal to `resolved_at` + 7 days, and `updated_at` equal to `closed_at`. The stored row holds the same values afterwards.
3. With the clock 1 second before that instant, the same reads show it `resolved` with `closed_at` null, and nothing is stored.
4. At that instant and after, the opener's reopen and comment, and the agent's take, resolve, and comment, each answer 409 `ticket_closed` with a `detail` saying the ticket is closed; the stored ticket and its comments are unchanged. `GET /tickets/{id}/comments` still answers 200.
5. Comments on `open`, `in_progress`, and `resolved` tickets are still accepted (201).
6. Closing happens inside the unit of work of every ticket use case, before the use case reads anything, so a list, a get, a comment list, a comment, a take, a resolve, and a reopen each see every due ticket already closed. No background job or timer exists.
7. Musts 2, 3, and 4 are shown with a stand in clock passed to `build_app` through a scratch entry in `scratch/`, deleted afterwards.
8. `ruff check .` and `mypy --strict ticketdesk` pass. `ruff format` runs only on files this task changes. The work is one signed commit on `main`; nothing is pushed.

## Context

You are `service-implementer`, the implementer that owns this whole repository; you are the only specialist. The lead owns `backlog/` and writes no code; you never edit `backlog/` or `ARCHITECTURE.md`. You do no work beyond this brief.

Quoted from the user: "after 7 days it is closed and nothing on it changes." and "Never run a docker command here. Git: init on main, signed commits, no push."

No test is written; each Must is shown by a run of the built program.

### Change map

- **Responsibility**: `services/tickets/lifecycle.py` gains the `WindowEnded` row of the transition table and the rule that a closed ticket takes no comment. `services/tickets/service.py` gains closing of due tickets at the start of every unit of work, and the comment check. `repositories/tickets/tickets.py` gains the query for resolved tickets due to close.
- **Dependency**: no new edge.
- **Boundary**: the cutoff time to a column value in the tickets store, through `format_timestamp`.
- **Seam**: every ticket and comment route on the process started by `python -m ticketdesk`; the stand in clock through `build_app(config, clock)`.
- **Reuse**: `transition`, `TicketEvent`, `REOPEN_WINDOW`, `reopen_deadline`, `reopen_window_open`, `TicketClosed`, `save_change`, `TicketService` and its unit of work use, `SqliteTicketWork`, `ticket_from_row`, `format_timestamp`.

### Function plan

Every `TicketService` use case opens its unit of work through one method, `_open_work(now: datetime) -> ContextManager[TicketWork]`, which enters `self._tickets.unit_of_work()` and calls `self._close_ended_windows(work, now)` before yielding the work. Each use case takes `now` from the clock once and passes it to both `_open_work` and any `transition` it runs.

- `services/tickets/lifecycle.py`: frozen `WindowEnded()`, added to `TicketEvent`. In `transition`, for `WindowEnded`: a status other than `resolved` raises its refusal (`closed` raises `TicketClosed`, any other `TicketNotResolved`); a window still open by `reopen_window_open` raises `TicketTransitionRefused` with a detail saying the window has not ended; else it returns the ticket with `status` `closed`, `closed_at` and `updated_at` `reopen_deadline(resolved_at)`. `ensure_commentable(ticket: Ticket) -> None` raises `TicketClosed` for `closed` and names the other three values as allowed.
- `services/tickets/ports.py`: `TicketWork.resolved_due_to_close(now: datetime) -> list[Ticket]`, the `resolved` tickets whose `resolved_at` is at or before `now - REOPEN_WINDOW`.
- `repositories/tickets/tickets.py`: `SqliteTicketWork.resolved_due_to_close` selects by `status = 'resolved' AND resolved_at <= ?` with the cutoff through `format_timestamp`.
- `services/tickets/service.py`: `_close_ended_windows(work, now) -> None` runs `transition(ticket, WindowEnded(), now)` and `save_change` for each due ticket. `add_comment` calls `ensure_commentable(ticket)` after `_visible_ticket`.

## Report

For each Must by number: what you ran and what came back, trimmed to what shows the result. Name the function that handles each of Musts 2, 4, 6. Report `ruff check .`, `mypy --strict ticketdesk`, the commit hash, and its `git log --show-signature` output.
