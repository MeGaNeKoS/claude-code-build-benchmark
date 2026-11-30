# Brief: E03/S03/T03 Reopen a ticket

## Must

1. `POST /tickets/:id/reopen` with the owner's token on a `resolved` ticket before 7 days have passed since `resolvedAt` answers `200` with the ticket in the `GET /tickets/:id` shape: `status:"open"`, `assigneeId:null`, `resolvedAt:null`, `updatedAt` now. `GET /tickets/:id` shows the same, and the agent's `POST /tickets/:id/take` on it then answers `200`.
2. On an `open` or `in_progress` ticket: `409 ticket_not_resolved`, `detail` naming the current status (for example "the ticket is in_progress; only a resolved ticket can be reopened"); the ticket is unchanged.
3. With the agent's token: `403 customers_only`, `detail` saying only the ticket's owner reopens it. With another customer's token: `404 not_found` as `GET /tickets/:id` answers it. Order of checks: visibility (404), role (403), state (409).
4. The window is 7 days in milliseconds, `now < resolvedAt + window` reopens. At `resolvedAt + window` minus one second it reopens. At exactly `resolvedAt + window` it answers `409 reopen_window_passed`, `detail` saying the 7 day reopen window ended and giving that instant as an ISO 8601 UTC time, and the ticket is `closed` afterwards in `GET /tickets/:id`, keeping its `assigneeId` and `resolvedAt`, with `updatedAt` the time of that request. The refusal and the close are one conditional write (`applyTransition`); a `stale` result re-reads once and decides again, as take and resolve do.
5. On a `closed` ticket, the owner's reopen answers `409 ticket_closed`, `detail` saying the ticket is closed and nothing on it changes.
6. A random UUID or non UUID id: `404 not_found`. Without a valid token: `401`.
7. Take, resolve, comments, open, list, and view answer as before.

Must 4 and 5 run through a scratch entry that builds the app with `buildApp` and a stand-in `Clock` it can move, served over HTTP like `src/main.ts` does; it is deleted before the commit.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

E03/S03/T04 comes next: a write (comment, take, resolve) on a `resolved` ticket at or past its 7 day mark is refused `409 ticket_closed` and closes the ticket in the same write, and housekeeping closes expired tickets every 60 seconds. Build the refuse and close result here so T04 reuses it for those events.

### Change map

- **Responsibility.** `tickets.transitions.ts`: the `reopen` event, the reopen window constant, and the decision that a refusal also closes the ticket. `tickets.service.ts`: `reopenTicket` through `changeTicketState`, which now writes the closed ticket when the decision says so. `tickets.types.ts`: the event, refusals, and result shape. `tickets.routes.ts`: `POST /tickets/:id/reopen`, the refusal mapping, and turning the window end into ISO text. `problem.ts`: categories `ticket_not_resolved` (409), `reopen_window_passed` (409), `ticket_closed` (409).
- **Dependency.** No new edge.
- **Boundary.** The window end crosses as milliseconds from the service; the route converts it to ISO text, as it does `resolvedAt`.
- **Seam.** `POST /tickets/:id/reopen` on the running service.
- **Reuse.** `transitionTicket`, `decideTake`, `decideResolve` in `tickets.transitions.ts`; `changeTicketState`, `attemptChange`, `findVisibleTicket` in `tickets.service.ts`; `applyTransition`, `listComments` in `tickets.store.ts` (unchanged); the take and resolve routes, `ticketDetail` and the refusal mapping in `tickets.routes.ts`; `writeProblem`; `buildApp` and `Clock` for the scratch entry.

### Function plan

Route `POST /tickets/:id/reopen` (with `requireActor`): `tickets.reopenTicket(actorOf(request), request.params.id)`; mapped as take and resolve are.

- `TicketEvent` gains `{ kind: "reopen" }`. `TicketRefusal` gains `{ kind: "customers_only"; action: "reopen" }`, `{ kind: "ticket_not_resolved"; status }`, `{ kind: "reopen_window_passed"; windowEndedAt: number }`, `{ kind: "ticket_closed" }`. The `customers_only` the open ticket use case returns keeps its current answer.
- `TransitionResult` becomes three named outcomes: the ticket changes (next ticket), the change is refused (refusal), or the change is refused and the ticket closes (refusal and the `ResolvedTicket<"closed">` to write). Take and resolve return only the first two.
- `decideReopen(ticket, actor, nowMilliseconds)`: not a customer gives `customers_only`; `open` or `in_progress` gives `ticket_not_resolved`; `closed` gives `ticket_closed`; `resolved` with `now >= resolvedAt + window` gives refuse and close with `reopen_window_passed` and `windowEndedAt`; else the `OpenTicket` with `assigneeId:null`, `resolvedAt:null`, `updatedAt` now. Every status is named; no default branch.
- `attemptChange`: for refuse and close, `applyTransition(ticket, closed)`; `stale` returns `"stale"` for the one re-read; `applied` returns the refusal.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes." "A change that does not make sense is refused with a clear reason." "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request you ran and what came back, over HTTP. Give the commit hash and `git log --show-signature -1` output.
