# Brief: E03/S03/T04 Close after seven days

## Must

1. A `resolved` ticket whose 7 day mark (`resolvedAt` plus the reopen window) has passed shows `status:"closed"` in `GET /tickets/:id` and in `GET /tickets` within 60 seconds of the mark, with no request touching it. It keeps `assigneeId` and `resolvedAt`; `updatedAt` is the time the housekeeping run closed it.
2. Housekeeping running again over tickets it already closed changes nothing: their `updatedAt` stays put.
3. On a `closed` ticket, reopen, take, resolve, and comment each answer `409 ticket_closed`, `detail` "the ticket is closed and nothing on it changes", and the ticket and its comments are unchanged. `GET /tickets/:id` and `GET /tickets` still answer `200`. Role refusals still come first: a customer's take or resolve answers `403 agents_only`, the agent's reopen `403 customers_only`. This changes the answer T01 and T02 gave for take and resolve on a `closed` ticket (`ticket_not_open`, `ticket_not_in_progress`).
4. A comment, take, or resolve on a `resolved` ticket at or past its 7 day mark, before housekeeping has closed it, answers `409 ticket_closed`, writes nothing else (no comment row), and the ticket is `closed` afterwards with `updatedAt` the time of that request. The refusal and the close are one conditional write, as reopen's is; a comment on a ticket that is still open to change is written only if the ticket's `status` and `updated_at` still match what the decision read, with the one re-read on `stale` that take uses.
5. A session past its `expires_at` is gone from the `sessions` table after the next housekeeping run; a live one stays.
6. Housekeeping runs once when the service starts and then every 60 seconds. A run that throws is logged at `error` with the error and the next run still happens.
7. On shutdown the service stops housekeeping before it closes the database, and the process still exits 0 within 10 seconds.
8. Open, list, view, comment on an open ticket, take, resolve, and reopen answer as before.

All of these run through a scratch entry that builds the app with `buildApp` and a stand-in `Clock` it can move, served over HTTP as `src/main.ts` does, with housekeeping started as `src/main.ts` starts it. Must 1, 2, 5, and 6 wait for real runs of the 60 second schedule, never a call to the run function. Must 7 uses the shutdown path `src/main.ts` uses, triggered from inside the process (on Windows a signal from another process ends Node without running its handler). The scratch is deleted before the commit.

## Context

You are `service-implementer`, the only specialist, owning every file except `backlog/`, and the git index. Write no tests.

This session runs headless and ends when no agent is working, so a background command dies with it. Run every command, build and lint included, in the foreground and wait for it, with a long timeout (up to 600000 ms). A server a run needs is started and stopped inside that one foreground command. A scratch run that waits for housekeeping takes a couple of minutes; that is fine in the foreground.

### Change map

- **Responsibility.** `src/server/jobs/housekeeping.ts` (new, the jobs module in the architecture document): the schedule, running both housekeeping use cases every 60 seconds and logging a failed run. `tickets.transitions.ts`: the expiry rule for every event (comment, take, resolve, reopen) and for housekeeping, and the `closed` refusals. `tickets.service.ts`: `addComment` through the same read, decide, conditional write, and one re-read; `closeExpiredTickets`. `tickets.store.ts`: the conditional comment write and listing expired resolved tickets. `accounts.service.ts` and `accounts.store.ts`: `purgeExpiredSessions`. `src/app.ts`: building housekeeping from the two services and the clock. `src/main.ts`: starting it and stopping it in `stopService`. `tickets.routes.ts`: mapping the comment route's new refusals.
- **Dependency.** `app -> jobs` and `jobs -> accounts, tickets` as the architecture document lists them; `jobs` never imports a store. `main` reaches housekeeping only through what `buildApp` returns.
- **Boundary.** None new.
- **Seam.** The running service: the HTTP routes, and the schedule `src/main.ts` starts.
- **Reuse.** `transitionTicket`, `REOPEN_WINDOW_MILLISECONDS`, `reopenResolvedTicket` in `tickets.transitions.ts`; `changeTicketState`, `attemptChange`, `writeChanged`, `writeRefusedAndClosed`, `findVisibleTicket` in `tickets.service.ts`; `applyTransition`, `ticketFromRow`, the index `tickets_status_resolved_at` in `tickets.store.ts` and `migrations/0001_initial.sql`; the index `sessions_expires_at`; `stopService` in `src/main.ts`; `writeProblem`; the Fastify logger (`rest.app.log`) for the job's logging.

### Function plan

Housekeeping, `startHousekeeping(deps: { tickets: TicketsService; accounts: AccountsService; logger: FastifyBaseLogger }): Housekeeping` in `src/server/jobs/housekeeping.ts`, with `Housekeeping = { stop(): void }` and a named 60 second interval: runs once, then on the interval; each run calls `tickets.closeExpiredTickets()` then `accounts.purgeExpiredSessions()`, logs the counts at `info`, and catches a thrown error, logging it at `error` (the next run retries). `stop` clears the timer; a run never starts after `stop`.

- `buildApp` returns `startHousekeeping: () => Housekeeping` beside `rest` and `bootstrapAgent`, wired with the two services and `rest.app.log`.
- `main` starts it after `listen`; `stopService` takes the `Housekeeping` and calls `stop()` before `db.close()`. A failure before housekeeping started stops nothing.
- `transitionTicket` gains `{ kind: "comment" }`, which changes only `updatedAt`. One rule, checked for every event after the role check and before the event's own state check: a `closed` ticket is refused `ticket_closed`; a `resolved` ticket with `now >= resolvedAt + window` is `refused_and_closed`, with `reopen_window_passed` for reopen and `ticket_closed` for the others. `transitions.ts` also exports `closeIfExpired(ticket: Ticket, nowMilliseconds: number): ResolvedTicket<"closed"> | undefined`, built from the same rule; nothing else builds a closed ticket.
- `addComment(actor, ticketId, input): { ok: true; comment } | { ok: false; error: TicketNotFoundError | TicketRefusal }`: find, `transitionTicket(ticket, { kind: "comment" }, …)`, on `changed` `tickets.insertComment(previous, comment)`, which returns `"applied" | "stale"`; one re-read on `stale`, a second `stale` throws. The route maps the refusals as take does.
- `insertComment(previous: Ticket, comment: Comment): TransitionOutcome` in the store: one transaction that moves `updated_at` only where `id`, `status`, and `updated_at` equal `previous`'s and inserts the comment only if that changed a row.
- `closeExpiredTickets(): number` on the tickets service: `tickets.listResolvedBefore(cutoff, CLOSE_BATCH_SIZE)` with `cutoff` from the window, each through `closeIfExpired` and `applyTransition`; a `stale` ticket is skipped (a request changed it; the next run sees it); repeats while a batch comes back full; returns the number closed.
- `listResolvedBefore(resolvedAtOrBefore: number, limit: number): Ticket[]` in the store: `status = 'resolved' AND resolved_at <= ?`, ordered by `resolved_at`.
- `purgeExpiredSessions(): number` on the accounts service, calling `deleteSessionsExpiredBy(nowMilliseconds): number` on the session store: deletes rows with `expires_at <= ?`, matching how `authenticate` treats an expired session.

From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." and "Check a file's length with `wc -l` before adding to it." From the user: "after 7 days it is closed and nothing on it changes." "A change that does not make sense is refused with a clear reason." "Never run a docker command here." "Git: init on main, signed commits, no push."

When done: `npm run build` and `npm run lint` exit 0 in the foreground, scratch deleted, one signed Conventional Commit (`feat(tickets): ...`) staging files by name.

## Report

For each Must by number, the request or event you ran and what came back, with timestamps for Must 1, 6, and 7. If `authenticate` treats `expires_at` differently from `<=`, say how and match it. Give the commit hash and `git log --show-signature -1` output.
