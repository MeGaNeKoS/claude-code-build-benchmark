# Brief: E03/S02/T02 Resolve a ticket

## Must

1. When an agent sends `POST /v1/tickets/{id}/resolve` (no body) on an `in_progress` ticket, the answer is 200 with the ticket body. The ticket has `status` `"resolved"`, with `resolved_at` and `updated_at` both set to the time of the resolve. `assigned_to` stays as it was, and a following `GET` shows the change.
2. Resolve on an `open` ticket, or on a `resolved` ticket inside its 7 days, answers 409 `ticket_transition_refused`. The `detail` names the current status, as `ticket is open; only an in_progress ticket can be resolved` or `ticket is resolved; only an in_progress ticket can be resolved`.
3. Resolve on a `closed` ticket, or on a `resolved` ticket 7 days or more after `resolved_at`, answers 409 `ticket_closed`. Show both by editing rows in a copy of a scratch database.
4. A customer resolving their own ticket answers 403 `permission_required` with detail `Only an agent can resolve a ticket.` A customer resolving another customer's ticket, or a ticket id that does not exist, gets the same 404 `not_found` that `GET /v1/tickets/{id}` gives. A refused resolve changes nothing stored.
5. Fire two resolves on one `in_progress` ticket at the same moment. Exactly one answers 200 and the other 409 `ticket_transition_refused`.
6. A non UUID `{id}` answers 400 `request_invalid` naming `id`. No token, or a bad token, gets the same 401 answers as `POST /v1/tickets`.
7. Take behaves as before: one take on an open ticket answers 200, and a second answers 409 with the take detail.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "Agents see every ticket, take an open one, and resolve it. A ticket goes open, in progress, resolved, closed." and "A change that does not make sense is refused with a clear reason." From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. Write no test: the user asked for none.

`ARCHITECTURE.md` binds this task: "resolve: an agent moves `in_progress` to `resolved` and `resolved_at` is set" and "Agents take, resolve, and comment on any ticket." So any agent may resolve, not only the assignee.

### Change map

- **Responsibility.**
  - `src/services/tickets/lifecycle.rs`: the `Resolve` arm of `transition`.
  - `src/services/tickets/ticket.rs`: `Ticket::resolved_at_time`, the field update for a resolve.
  - `src/services/tickets/service.rs`: `resolve_ticket`.
  - `src/server/rest/ticket_changes.rs`: the resolve route and `RESOLVE_WORDING`.
- **Dependency.** No new edge.
- **Seam.** `POST /v1/tickets/{id}/resolve` on the running binary.
- **Reuse.**
  - `apply_change`, `ChangeTicketError`, and `update_ticket_status`, as built in take.
  - `change_problem` and `ChangeWording`.
  - The path parsing in `take_ticket`.

### Function plan

`src/server/rest/ticket_changes.rs`
- `ticket_change_routes()` adds `POST /tickets/{id}/resolve`, routed to `resolve_ticket`.
- `async fn resolve_ticket(...)` follows the same steps as `take_ticket`, calling `state.tickets.resolve_ticket` and using `RESOLVE_WORDING`. Where the two handlers would share all but those two names, extract the shared steps into one function that takes the wording. If you do, the service call arrives through the `TicketChange` value, never through a boolean.
- `const RESOLVE_WORDING` holds `only_from: "only an in_progress ticket can be resolved"` and `permission: "Only an agent can resolve a ticket."`.

`src/services/tickets/service.rs`
- `pub async fn resolve_ticket(&self, actor: &Actor, id: TicketId) -> Result<Ticket, ChangeTicketError>`: `self.apply_change(actor, id, TicketChange::Resolve { by: *actor }).await`.

`src/services/tickets/lifecycle.rs`
- `TicketChange` gains `Resolve { by: Actor }`.
- In `transition`, the `Resolve { by }` arm runs these checks in order:
  1. `by.role` is not `Agent`, which gives `PermissionRequired`.
  2. `!accepts_writes(ticket, now)` gives `Closed`.
  3. A status other than `InProgress` gives `WrongStatus { current }`.
  4. Otherwise `Ok(ticket.clone().resolved_at_time(now))`.

`src/services/tickets/ticket.rs`
- `pub(super) fn resolved_at_time(self, now: OffsetDateTime) -> Ticket` sets three fields: `status` to `Resolved`, `resolved_at` to `Some(now)`, and `updated_at` to `now`.

### What Breaks

- Lost update under concurrency: Must 5.
- Writing to a record in a final state: Must 3.
- Permission versus probing: Must 4.

## Report

Answer each Must by number. For each, give the request and the full response (status and body). For Must 3, give the setup SQL as well. For Must 5, give the command that fires the two resolves and both responses. List the functions and types added or changed, each with its file, and any departure from the plan with its reason. Give the commit hash and `git log --show-signature -1`.
