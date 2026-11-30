# Brief: E03/S03/T02 Resolve a ticket

## Must

1. `POST /tickets/:id/resolve` with the assignee's token on an `in_progress` ticket answers `200` with the ticket in the `GET /tickets/:id` shape: `status:"resolved"`, `assigneeId` unchanged, `resolvedAt` and `updatedAt` both now; `GET /tickets/:id` shows the same.
2. On an `open` or `resolved` ticket: `409 ticket_not_in_progress`, `detail` naming the current status (for example "the ticket is open; only an in_progress ticket can be resolved"); the ticket is unchanged.
3. By an agent who is not the assignee, on an `in_progress` ticket: `403 not_assignee`, `detail` saying only the assigned agent resolves it. Config creates one agent, so this is shown through a scratch entry that adds a second agent row.
4. With a customer's token: `403 agents_only` on their own ticket, `404 not_found` on another's. Order of checks: visibility (404), role (403 `agents_only`), state (409), then assignee (403 `not_assignee`).
5. A random UUID or non UUID id: `404 not_found`. Without a valid token: `401`.
6. `POST /tickets/:id/take` on a `resolved` ticket now answers `409 ticket_not_open` naming `resolved`, over HTTP. The other routes answer as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `tickets.transitions.ts`: the `resolve` event in `transitionTicket`. `tickets.service.ts`: the resolve use case, sharing the take use case's read, decide, conditional write, and one re-read on `stale`, so both run through one function that takes the event. `tickets.routes.ts`: `POST /tickets/:id/resolve`. `problem.ts`: categories `ticket_not_in_progress` (409) and `not_assignee` (403).
- **Dependency.** No new edge.
- **Boundary.** None new.
- **Seam.** `POST /tickets/:id/resolve` on the running service.
- **Reuse.** `transitionTicket` in `src/services/tickets/tickets.transitions.ts`; `takeTicket`, `findVisibleTicket` in `tickets.service.ts`; `TicketEvent`, `TicketRefusal`, `TransitionResult`, `ResolvedTicket` in `tickets.types.ts`; `applyTransition`, `findTicket`, `listComments` in `tickets.store.ts`; the take route, `ticketDetail`, the refusal mapping in `tickets.routes.ts`; `writeProblem`.

### Function plan

Route `POST /tickets/:id/resolve` (with `requireActor`): `tickets.resolveTicket(actorOf(request), request.params.id)`; mapped as take is.

- `transitionTicket` gains `{ kind: "resolve" }`: not an agent gives `agents_only`; a ticket not `in_progress` gives `ticket_not_in_progress` with its status; an `in_progress` ticket whose `assigneeId` is not the actor gives `not_assignee`; else the `ResolvedTicket<"resolved">` with `resolvedAt` and `updatedAt` now.
- One service function, `changeTicketState(actor, ticketId, event)`, holds the read, `transitionTicket`, `applyTransition`, the one re-read on `stale`, and `listComments`; `takeTicket` and `resolveTicket` call it with their event.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "A change that does not make sense is refused with a clear reason." "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back, over HTTP to the spawned server except Must 3's second agent. Give the commit hash and `git log --show-signature -1` output.
