# Brief: E03/S03/T01 Take a ticket

## Must

1. `POST /tickets/:id/take` (no body needed) with the agent's token on an `open` ticket answers `200` with the ticket in the `GET /tickets/:id` shape, comments included: `status:"in_progress"`, `assigneeId` the agent's id, `updatedAt` now; `GET /tickets/:id` shows the same.
2. On a ticket that is `in_progress` or `resolved`: `409 ticket_not_open`, `detail` naming the current status (for example "the ticket is in_progress; only an open ticket can be taken"); the ticket is unchanged.
3. With a customer's token on their own ticket: `403 agents_only`, `detail` saying only agents take tickets; on another customer's ticket: `404 not_found` as `GET /tickets/:id` answers it. Order of checks: visibility (404), then role (403), then state (409).
4. A random UUID or non UUID id: `404 not_found`. Without a valid token: `401`.
5. Two take requests on one open ticket fired together with the agent's token: one `200`, one `409 ticket_not_open`. The store's write only succeeds when the ticket's stored status and `updated_at` are still the ones the decision was made from.
6. The other routes answer as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

This task starts the ticket state machine that E03/S03/T02 (resolve), T03 (reopen), and T04 (close after 7 days) extend. Build it so those add an event each and change nothing else.

### Change map

- **Responsibility.** `src/services/tickets/tickets.transitions.ts` (new file): the one transition function. It takes the current `Ticket`, an event, the actor, and the time, and returns the next `Ticket` or a refusal; no other code builds a ticket in a new state. `src/services/tickets/tickets.service.ts`: the `takeTicket` use case. `src/repositories/tickets/`: the conditional write of a transition. `src/server/rest/tickets.routes.ts`: `POST /tickets/:id/take` and mapping the refusals. `src/server/rest/problem.ts`: categories `agents_only` (403) and `ticket_not_open` (409).
- **Dependency.** No new edge.
- **Boundary.** None new: the path id goes in as given; the `Actor` comes from `requireActor`.
- **Seam.** `POST /tickets/:id/take` on the running service.
- **Reuse.** `findVisibleTicket`, `createTicketsService`, `TicketsDependencies` in `tickets.service.ts`; `canSeeTicket` in `tickets.rules.ts`; `Ticket`, `OpenTicket`, `InProgressTicket`, `TicketStore`, `TicketNotFoundError`, `TicketsService` in `tickets.types.ts`; `findTicket`, `listComments`, `ticketFromRow` in `src/repositories/tickets/tickets.store.ts`; `ticketDetail`, `problemForTicketNotFound`, `TICKET_PATH` in `tickets.routes.ts`; `requireActor`, `actorOf`; `writeProblem`; `Actor`, `Clock`.

### Function plan

Route `POST /tickets/:id/take` (with `requireActor`): `tickets.takeTicket(actorOf(request), request.params.id)`; success `200` with `ticketDetail(ticket, comments)`; refusals map to their categories, each with a `detail` the refusal carries.

- `transitionTicket(ticket: Ticket, event: TicketEvent, actor: Actor, nowMilliseconds: number): TransitionResult` in `tickets.transitions.ts`. `TicketEvent` is a union with one member now, `{ kind: "take" }`. `TransitionResult` is `{ ok: true, ticket: Ticket } | { ok: false, refusal: TicketRefusal }`, `TicketRefusal` a union of named kinds, each carrying what its detail needs (`agents_only`; `ticket_not_open` with the current status). For `take`: an actor who is not an agent is refused `agents_only`; a ticket that is not `open` is refused `ticket_not_open`; else the `InProgressTicket` with the actor as assignee and `updatedAt` now. Branching on `ticket.status` names every status; there is no default branch.
- `takeTicket(actor: Actor, ticketId: TicketId): { ok: true, ticket: Ticket, comments: Comment[] } | { ok: false, error: TicketNotFoundError | TicketRefusal }` on the service: `findVisibleTicket`; none gives `ticket_not_found`; `transitionTicket(ticket, { kind: "take" }, actor, clock.nowMilliseconds())`; a refusal is returned; `tickets.applyTransition(ticket, next)`; `stale` re-reads the ticket and decides once more from the fresh one (its refusal is the answer; a second `stale` throws, answered as 500); `applied` returns the next ticket and `listComments`.
- `applyTransition(previous: Ticket, next: Ticket): "applied" | "stale"` on the store: one `UPDATE` of `status`, `assignee_id`, `resolved_at`, `updated_at` where `id`, `status`, and `updated_at` equal `previous`'s; zero rows changed is `stale`.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "A change that does not make sense is refused with a clear reason." "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back (for Must 5, the two concurrent requests over HTTP to the spawned server, and the `applyTransition` stale path shown by a scratch entry that changes the row between the read and the write). Name the function that handles the What Breaks line for a store (two writers race) and for many requests at once (shared state), or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
