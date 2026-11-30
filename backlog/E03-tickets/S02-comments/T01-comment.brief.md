# Brief: E03/S02/T01 Comment on a ticket

## Must

1. `POST /tickets/:id/comments {"body":"  It still jams. "}` with the owner's token answers `201 {id, ticketId, authorId, authorRole:"customer", body:"It still jams.", createdAt}`; with the agent's token, `authorRole:"agent"`. `id` is a UUID, `createdAt` ISO 8601 UTC.
2. `GET /tickets/:id` then lists both comments oldest first, and the ticket's `updatedAt` equals the last comment's `createdAt`. The comment row and the ticket's `updated_at` change are written in one transaction: if either write fails, neither remains.
3. Another customer's token, a random UUID, or a non UUID id answers `404 not_found` with `detail` "no ticket matches this id", the same body apart from `request_id`, and no row is written.
4. Body missing, not a string, empty or only whitespace, or over 5,000 characters after trimming: `400 request_invalid` with one `{field, code, detail}` entry for `body`; a request body that is not a JSON object gives the one `body` entry with code `not_object`. Authentication is checked before the body.
5. Without a valid token: `401` as the other ticket routes answer it.
6. The other routes answer as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

Closed tickets refusing comments comes in E03/S03/T04, with the state machine; this task adds no status check.

### Change map

- **Responsibility.** `src/services/tickets/`: the comment body rule (5,000, named in `tickets.rules.ts`), the `addComment` use case. `src/repositories/tickets/`: inserting a comment and moving the ticket's `updated_at` in one transaction. `src/server/rest/tickets.routes.ts`: `POST /tickets/:id/comments`, decoding the body, the `201` with the comment JSON.
- **Dependency.** No new edge.
- **Boundary.** The body is `unknown` until the `zod` shape and `parseCommentBody` give a `CommentBody`. The comment's `authorRole` is copied from the `Actor` at write time.
- **Seam.** `POST /tickets/:id/comments`, then `GET /tickets/:id`, on the running service.
- **Reuse.** `viewTicket`, `canSeeTicket` (in `tickets.rules.ts`), `parseTitle` as the pattern for a rule; `Comment`, `TicketStore`, `TicketsService` in `tickets.types.ts`; `findTicket`, `listComments`, the comment row mapping in `src/repositories/tickets/tickets.store.ts`; `decodeField`, `invalidRequestProblem` in `field.decoding.ts`; `NOT_OBJECT_BODY_ERROR`, `writeProblem` in `problem.ts`; the comment JSON and `ticket_not_found` mapping in `tickets.routes.ts`; `requireActor`, `actorOf`. Libraries: `zod`, `better-sqlite3` `transaction`, `node:crypto` `randomUUID` (through the service's `newId`).

### Function plan

Route `POST /tickets/:id/comments` (with `requireActor`): decode the body to `{ body: CommentBody }` or field errors (400); `tickets.addComment(actorOf(request), request.params.id, input)`; success `201` with the comment JSON; `ticket_not_found` as `GET /tickets/:id` maps it.

- `parseCommentBody(raw: string): CommentBody | RuleViolation` in tickets rules, trimming first.
- `addComment(actor: Actor, ticketId: TicketId, input: { body: CommentBody }): { ok: true, comment: Comment } | { ok: false, error: { kind: "ticket_not_found" } }` on the tickets service: `tickets.findTicket(ticketId)`; none, or `canSeeTicket` false, gives `ticket_not_found`; else `tickets.insertComment(comment)` with `createdAt` now and `authorRole` from the actor.
- `insertComment(comment: Comment): void` on the store: inserts the comment and sets the ticket's `updated_at` to `comment.createdAt`, one transaction; a ticket row count other than 1 throws, rolling back.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back (for Must 2's transaction, a scratch entry that makes the second write fail and shows no comment row remains). Name the function that handles each What Breaks line for a store (a write spanning several records fails midway) and a duty owed on every exit (the transaction), or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
