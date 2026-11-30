# Brief: E03/S01/T01 Open a ticket

## Must

1. `POST /tickets {"title":"  Printer jam ","description":" It jams. "}` with a customer's bearer token answers `201` with `{id, title:"Printer jam", description:"It jams.", status:"open", ownerId, assigneeId:null, createdAt, updatedAt, resolvedAt:null, comments:[]}`: `id` a UUID, `ownerId` the customer's id, `createdAt` equal to `updatedAt`, times ISO 8601 UTC. One `tickets` row holds it.
2. No `Authorization` header answers `401 authorization_required`. A header that is not `Bearer <token>`, a token with no session, and a token whose session has expired answer `401 authorization_invalid`. Both carry `WWW-Authenticate: Bearer`, and their `detail` says which. Expiry is shown through a scratch entry with a stand-in clock: a token is accepted until `expires_at` and refused at and after it.
3. The agent's token answers `403 customers_only`, `detail` saying only customers open tickets; no row is written.
4. Title missing, not a string, empty or only whitespace, or over 200 characters after trimming; description missing, not a string, empty or only whitespace, or over 10,000 characters after trimming: `400 request_invalid` with one `{field, code, detail}` entry per bad field, as sign up does. A body that is not a JSON object gives the one `body` entry. Authentication is checked before the body: a bad body without a token answers `401`.
5. The token appears in no log line.
6. Sign up, sign in, and the agent bootstrap behave as before.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command.

### Change map

- **Responsibility.** `src/services/accounts/`: `authenticate`, turning a token into an `Actor` (`{ userId, role }`, a type accounts owns) or a refusal, through the session's hash and the clock. `src/repositories/accounts/`: finding a session and its user by token hash. `src/services/tickets/` (new folder, the tickets module in the architecture document): the ticket types, the title and description rules (limits named there), the tickets store interface it needs, its product errors, and the `openTicket` use case. `src/repositories/tickets/` (new folder, the tickets store module): inserting a ticket and mapping rows. `src/server/rest/`: one function that owns reading `Authorization: Bearer` and calling `authenticate` for every ticket route; `tickets.routes.ts` with `POST /tickets`; the body field decoding now in `accounts.routes.ts` (`decodeField`, `notStringError`, the request invalid problem) moves to one rest file of its own that both route files call; new categories `authorization_required` (401), `authorization_invalid` (401), `customers_only` (403).
- **Dependency.** rest -> accounts, tickets; tickets -> accounts (for `Actor`, `UserId`, `Role`), clock; tickets store -> tickets, accounts, database; app -> tickets, tickets store. All in the architecture document's list. tickets never imports a store, rest, or Fastify; rest never imports a store.
- **Boundary.** The `Authorization` header becomes an `Actor` in rest through `accounts.authenticate`; only the `Actor` reaches tickets. The body is `unknown` until the `zod` shape and the tickets rules give a title and a description. A `tickets` row becomes a `Ticket` in the tickets store. `Ticket` becomes JSON in rest.
- **Seam.** `POST /tickets` on the running service, with a token from `POST /auth/signin`.
- **Reuse.** `hashSessionToken`, `SESSION_LIFETIME_MILLISECONDS` in `src/services/accounts/accounts.session.ts`; `createAccountsService`, `AccountsDependencies` in `accounts.service.ts`; `UserId`, `Role`, `SessionStore` in `accounts.types.ts`; `createAccountsStore` in `src/repositories/accounts/accounts.store.ts`; `decodeField`, `notStringError`, `invalidRequestProblem`, `NOT_OBJECT_BODY_ERROR`, `INVALID_FIELDS_DETAIL`, `writeProblem`, `ProblemRequest`, `FieldError` from `src/server/rest/accounts.routes.ts` and `problem.ts`; `buildRestServer`, `RestServerOptions` in `server.ts`; `buildApp` in `src/app.ts`; `Clock`. Libraries: `zod`, `better-sqlite3`, `node:crypto` `randomUUID`.

### Function plan

Route `POST /tickets` in `src/server/rest/tickets.routes.ts`, registered from `buildRestServer` with the tickets service: `actor = await authenticateRequest(request)`, refusal answers its 401; decode the body to `{ title, description }` or field errors (400); `tickets.openTicket(actor, input)`; success `201` with the ticket JSON (`comments: []`); failure maps the product error.

- `authenticateRequest(request, accounts): AuthenticationResult` in rest: no header gives `authorization_required`; not the `Bearer` scheme with one token gives `authorization_invalid`; else `accounts.authenticate(token)`.
- `authenticate(token: string): { ok: true, actor: Actor } | { ok: false, error: { kind: "token_invalid" } }` on the accounts service: `sessions.findSessionByTokenHash(hashSessionToken(token))`; none, or `expiresAt <= clock.nowMilliseconds()`, gives `token_invalid`.
- `findSessionByTokenHash(tokenHash: string): { userId: UserId, role: Role, expiresAt: number } | undefined` on the accounts store.
- `parseTitle(raw: string): Title | RuleViolation` and `parseDescription(raw: string): Description | RuleViolation` in tickets, trimming first.
- `openTicket(actor: Actor, input: { title: Title, description: Description }): OpenTicketResult` on the tickets service, built with `{ tickets: TicketStore, clock: Clock, newId: () => TicketId }`: an agent gives `customers_only`; else `tickets.insertTicket(ticket)` with status `open`, `assigneeId` and `resolvedAt` null, `createdAt` and `updatedAt` now.
- `Ticket` is one type whose status decides which fields hold values: `open` has no assignee and no resolve time; `in_progress` has an assignee; `resolved` and `closed` have an assignee and a resolve time. Model it as a union on `status` so a ticket with an impossible combination cannot be built; the store maps a row into it and refuses a row that fits no variant (an error that propagates).
- `insertTicket(ticket: Ticket): void` from `createTicketsStore(db: DatabaseConnection)`.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or command you ran and what came back. Name the function that handles each What Breaks line for a server (input reaching a log; a probe for a hidden record) and for text built for another parser (the `Authorization` header), or why a line does not apply. Give the commit hash and `git log --show-signature -1` output.
