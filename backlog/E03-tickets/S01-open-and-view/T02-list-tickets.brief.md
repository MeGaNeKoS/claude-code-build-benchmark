# Brief: E03/S01/T02 List tickets

## Must

1. `GET /tickets` with a customer's token answers `200 {items, nextCursor}`: `items` holds only that customer's tickets, newest first (by `createdAt`, then `id`, both descending), each with the fields of the `POST /tickets` response except `comments`, which list items do not carry.
2. With the agent's token, `items` holds every customer's tickets in the same order.
3. Default page size is 20. `?limit=2` returns 2 items and a non null `nextCursor`; `?limit=2&cursor=<it>` returns the next 2, with no ticket repeated and none skipped across all pages, including tickets that share one `createdAt` millisecond; the last page has `nextCursor: null`. A customer's cursor pages only through that customer's tickets.
4. `limit` of 0, over 100, not a whole number (`abc`, `2.5`, `-1`), or given twice, and a `cursor` that does not decode to a position: `400 request_invalid` with one `{field, code, detail}` entry per bad parameter (`field` is `limit` or `cursor`). Unknown query parameters are ignored.
5. Without a valid token: `401` as `POST /tickets` answers it.
6. `POST /tickets` answers as before, `comments: []` included.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/tickets/`: the page size rule (default 20, 1 to 100, named constants in `tickets.rules.ts`), the `TicketPosition` type (`{ createdAt, id }`), and the `listTickets` use case, which decides whose tickets an actor sees. `src/repositories/tickets/`: the keyset page query and the row to `Ticket` mapping, which refuses a row that fits no `Ticket` variant with an error that propagates. `src/server/rest/`: `GET /tickets`, decoding the query, encoding and decoding the opaque cursor, the list response; the ticket JSON is split into a summary (no `comments`) that the list uses and a detail (`comments`) that `POST /tickets` uses.
- **Dependency.** No new edge.
- **Boundary.** The query string is `unknown` until rest's `zod` schema and the tickets page size rule give a limit, and the cursor text decodes to a `TicketPosition`; the cursor is base64url of JSON, built with `JSON.stringify` and `Buffer`, never joined by hand, and decoded with a `zod` schema. Rows become `Ticket`s in the store.
- **Seam.** `GET /tickets` on the running service.
- **Reuse.** `registerTicketRoutes`, `ticketResponse`, `problemForTicketsError` in `src/server/rest/tickets.routes.ts`; `requireActor`, `actorOf` in `authentication.ts`; `invalidRequestProblem` in `field.decoding.ts`; `writeProblem`, `FieldError` in `problem.ts`; `createTicketsService`, `TicketsDependencies` in `src/services/tickets/tickets.service.ts`; `Ticket`, `TicketStore`, `TicketsService` in `tickets.types.ts`; `createTicketsStore` in `src/repositories/tickets/tickets.store.ts`; `Actor` in accounts. Libraries: `zod`, `better-sqlite3`.

### Function plan

Route `GET /tickets` (with `requireActor`): decode the query to `{ limit, after?: TicketPosition }` or field errors (400); `tickets.listTickets(actorOf(request), page)`; `200 { items: summaries, nextCursor: encodeCursor(page.next) or null }`.

- `parsePageSize(raw: string | undefined): PageSize | RuleViolation` in tickets rules: absent gives the default.
- `listTickets(actor: Actor, request: { limit: PageSize, after?: TicketPosition }): { items: Ticket[], next: TicketPosition | null }` on the tickets service: a customer gives `tickets.listPage({ ownerId: actor.userId, limit, after })`; an agent gives `tickets.listPage({ limit, after })`. `next` is the last item's position when there are more tickets past this page, else null.
- `listPage(query: { ownerId?: UserId, limit: PageSize, after?: TicketPosition }): { items: Ticket[], more: boolean }` on the store: newest first, strictly after `after` in that order, reading one row past `limit` to set `more`, using the `(owner_id, created_at, id)` and `(created_at, id)` indexes.
- `encodeCursor(position: TicketPosition): string` and `decodeCursor(text: string): TicketPosition | undefined` in rest.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back (for Must 3, the ids across pages, with at least 5 tickets sharing one millisecond, made through a scratch entry with a stand-in clock). Name the function that handles each What Breaks line for a store (a row written by an older version) and for text built for another parser (the cursor), or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
