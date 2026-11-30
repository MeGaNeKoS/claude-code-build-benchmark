# Brief: E03/S01/T03 View one ticket

## Must

1. `GET /tickets/:id` with the owner's token answers `200` with the ticket in the `POST /tickets` response shape, its `comments` array holding the ticket's comments oldest first (by `createdAt`, then `id`), each `{id, ticketId, authorId, authorRole, body, createdAt}`. With no comments yet the array is empty; show the order with comment rows a scratch entry inserts.
2. With the agent's token it answers `200` for any customer's ticket.
3. With another customer's token it answers `404 not_found` with `detail` "no ticket matches this id", the same body apart from `request_id` as for a random UUID that names no ticket, and for an id that is not a UUID. Show the three bodies side by side.
4. Without a valid token: `401` as the other ticket routes answer it.
5. `POST /tickets` and `GET /tickets` answer as before; an unknown route still answers `404 not_found` with its own detail.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/tickets/`: the `Comment` type (`authorRole` is accounts' `Role`), the rule of who may see a ticket, and the `viewTicket` use case with its `ticket_not_found` product error. `src/repositories/tickets/`: finding one ticket by id, and listing a ticket's comments with their row mapping. `src/server/rest/tickets.routes.ts`: `GET /tickets/:id`, the comment JSON, and the ticket detail JSON carrying real comments. `src/server/rest/problem.ts`: `writeProblem` already takes a per instance `detail`; `not_found` is reused with the ticket detail.
- **Dependency.** No new edge.
- **Boundary.** The `:id` path text goes to the service as given; a text that names no ticket finds none. Rows become `Ticket` and `Comment` in the store.
- **Seam.** `GET /tickets/:id` on the running service.
- **Reuse.** `registerTicketRoutes`, `ticketDetail`, `ticketSummary`, `problemForTicketsError` in `src/server/rest/tickets.routes.ts`; `requireActor`, `actorOf` in `authentication.ts`; `writeProblem` in `problem.ts`; `createTicketsService`, `listTickets` in `src/services/tickets/tickets.service.ts`; `Ticket`, `TicketStore`, `TicketsError`, `TicketsService` in `tickets.types.ts`; `createTicketsStore`, `ticketVariantFromRow` in `src/repositories/tickets/tickets.store.ts`; `Actor`, `Role` in accounts.

### Function plan

Route `GET /tickets/:id` (with `requireActor`): `tickets.viewTicket(actorOf(request), request.params.id)`; success `200` with `ticketDetail(ticket, comments)`; `ticket_not_found` gives `not_found` with the ticket detail.

- `viewTicket(actor: Actor, ticketId: TicketId): { ok: true, ticket: Ticket, comments: Comment[] } | { ok: false, error: { kind: "ticket_not_found" } }` on the tickets service: `tickets.findTicket(ticketId)`; none, or `canSeeTicket(actor, ticket)` false, gives `ticket_not_found`; else `tickets.listComments(ticket.id)`.
- `canSeeTicket(actor: Actor, ticket: Ticket): boolean` in tickets, the one place this rule lives: an agent sees every ticket; a customer sees a ticket whose `ownerId` is theirs. Later tasks call it.
- `findTicket(id: TicketId): Ticket | undefined` and `listComments(ticketId: TicketId): Comment[]` on the store.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back. Name the function that handles the What Breaks line for a server about a probe for a hidden record, and say whether the three 404 cases differ in time. Give the commit hash and `git log --show-signature -1` output.
