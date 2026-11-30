# Brief: E03/S03/T01 Reopen a ticket

## Must

1. When the opener sends `POST /v1/tickets/{id}/reopen` (no body) on a `resolved` ticket less than 7 days after `resolved_at`, the answer is 200 with the ticket body. The ticket has `status` `"open"`, `assigned_to` `null`, `resolved_at` `null`, and `updated_at` set to the time of the reopen. A following `GET` shows the change.
2. The same request 7 days or more after `resolved_at` answers 409 `reopen_window_ended`. The `detail` is `the reopen window ended at <time>`, where `<time>` is `resolved_at` plus 7 days in RFC 3339 UTC. Show this through a scratch entry with a stand-in clock, on both sides of the 7 day mark: 1 second before the mark answers 200, and exactly at the mark answers 409.
3. Reopen on a `closed` ticket also answers 409 `reopen_window_ended`, with the time the window ended (its `closed_at`). Show this by editing a row in a copy of a scratch database.
4. Reopen on an `open` or `in_progress` ticket answers 409 `ticket_transition_refused`. The `detail` names the current status, as `ticket is open; only a resolved ticket can be reopened`.
5. The agent reopening answers 403 `permission_required` with detail `Only the customer who opened a ticket can reopen it.` Another customer reopening, or a ticket id that does not exist, gets the same 404 `not_found` that `GET /v1/tickets/{id}` gives. A refused reopen changes nothing stored.
6. A reopened ticket can be taken and resolved again, and its new `resolved_at` starts a new 7 day window. Show this with the stand-in clock: a reopen at the new `resolved_at` plus 6 days answers 200, even though the first `resolved_at` plus 7 days has passed.
7. A non UUID `{id}` answers 400 `request_invalid` naming `id`. No token, or a bad token, gets the same 401 answers as `POST /v1/tickets`.
8. Take and resolve behave as before. Show this with one refused take detail and one refused resolve detail.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes. A change that does not make sense is refused with a clear reason." The user ruled on the case where a reopen comes past the window: "Option 1". That means reopen always answers `reopen_window_ended` from the 7 day mark, whether or not the stored status is `closed` yet. Comment, take, and resolve on such a ticket answer `ticket_closed`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. Write no test: the user asked for none.

The stand-in clock scratch entry goes under `examples/`, which git does not track. It calls `app::serve` with its own `Clock`, as the open ticket task's expiry run did. Delete it before the lint and the commit.

`ARCHITECTURE.md` binds this task:
- "reopen: the opener moves `resolved` to `open` while now is before `resolved_at` plus 7 days; assignee and `resolved_at` are cleared"
- "close: ... `closed_at` is `resolved_at` plus 7 days"
- "Refusals: `ticket_transition_refused`, `reopen_window_ended`, and `ticket_closed` are 409; `permission_required` is 403"

### Change map

- **Responsibility.**
  - `src/services/tickets/lifecycle.rs`: the `Reopen` arm of `transition`, and the refusal `WindowEnded`.
  - `src/services/tickets/ticket.rs`: `Ticket::reopened`.
  - `src/services/tickets/service.rs`: `reopen_ticket`.
  - `src/server/rest/ticket_changes.rs`: the reopen route, `REOPEN_WORDING`, `ChangeKind::Reopen`, and the mapping of `WindowEnded`.
  - `src/server/rest/problem.rs`: `REOPEN_WINDOW_ENDED`.
- **Dependency.** No new edge.
- **Seam.** `POST /v1/tickets/{id}/reopen` on the running binary.
- **Reuse.** `apply_change`, `ChangeTicketError`, `update_ticket_status`, `change_ticket`, `change_problem`, `wrong_status_problem`, `TICKET_WINDOW`, and `response_format_failed`, which handles a time that fails to format.

### Function plan

`src/services/tickets/lifecycle.rs`
- `TicketChange` gains `Reopen { by: Actor }`.
- `TransitionRefusal` gains `WindowEnded { ended_at: OffsetDateTime }`.
- `fn reopen(ticket: &Ticket, by: Actor, now: OffsetDateTime) -> Result<Ticket, TransitionRefusal>` runs these checks in order:
  1. `by.role` is not `Customer`, which gives `PermissionRequired`. The opener check is already done, because `visible_ticket` hides other customers' tickets.
  2. A status of `Open` or `InProgress` gives `WrongStatus { current }`.
  3. A status of `Closed` gives `WindowEnded { ended_at }`. `ended_at` is `closed_at`, or else `resolved_at + TICKET_WINDOW`. With neither set, the refusal is `Closed`.
  4. A status of `Resolved` with no `resolved_at` gives `Closed`.
  5. A `Resolved` ticket where `now >= resolved_at + TICKET_WINDOW` gives `WindowEnded { ended_at: resolved_at + TICKET_WINDOW }`.
  6. Otherwise `Ok(ticket.clone().reopened(now))`.

`src/services/tickets/ticket.rs`
- `pub(super) fn reopened(self, now: OffsetDateTime) -> Ticket` sets four fields: `status` to `Open`, `assigned_to` to `None`, `resolved_at` to `None`, and `updated_at` to `now`.

`src/services/tickets/service.rs`
- `pub async fn reopen_ticket(&self, actor: &Actor, id: TicketId) -> Result<Ticket, ChangeTicketError>`: `self.apply_change(actor, id, TicketChange::Reopen { by: *actor }).await`.

`src/server/rest/problem.rs`
- `pub const REOPEN_WINDOW_ENDED: ErrorCode` has these fields:
  - `name: "reopen_window_ended"`
  - `title: "Reopen window ended"`
  - `status: StatusCode::CONFLICT`
  - `problem_type: "urn:ticket-desk:problem:reopen-window-ended"`
  - `detail: "The 7 day window to reopen this ticket has ended."`
- It is a product code and does not go into `ERROR_CODES`.

`src/server/rest/ticket_changes.rs`
- `ticket_change_routes()` adds `POST /tickets/{id}/reopen`, routed to `reopen_ticket`, which calls `change_ticket` with `ChangeKind::Reopen` and `REOPEN_WORDING`.
- `ChangeKind::Reopen` dispatches to `state.tickets.reopen_ticket`.
- `const REOPEN_WORDING` holds `only_from: "only a resolved ticket can be reopened"` and `permission: "Only the customer who opened a ticket can reopen it."`.
- `change_problem` maps `Refused(TransitionRefusal::WindowEnded { ended_at })` to `AppError::new(REOPEN_WINDOW_ENDED, format!("the reopen window ended at {}", ended_at formatted as RFC 3339))`. A format failure goes through `response_format_failed`.

### What Breaks

- Time boundaries: Must 2 sits exactly on the mark, where `now == resolved_at + 7 days` is refused.
- Writing to a record in a final state: Must 3.
- Permission versus probing: Must 5.
- Lost update under concurrency: reopen goes through the conditional `update_ticket_status`, as take does.

## Report

Answer each Must by number. For each, give the request and the full response (status and body). For Musts 2 and 6, give the stand-in clock times used. For Must 3, give the setup SQL. List the functions and types added or changed, each with its file, and any departure from the plan with its reason. Confirm the `examples/` entry is deleted. Give the commit hash and `git log --show-signature -1`.
