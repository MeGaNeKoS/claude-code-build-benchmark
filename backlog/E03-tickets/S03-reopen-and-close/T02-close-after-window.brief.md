# Brief: E03/S03/T02 Close after the window

## Must

1. A job in the running service makes a pass once at startup and then once every 60 seconds. Each pass sets every `resolved` ticket whose `resolved_at` is 7 days or more before now to `closed`, with `closed_at` equal to `resolved_at` plus 7 days. Show this through a scratch entry with a stand-in clock: after the clock passes a ticket's mark, `GET /v1/tickets/{id}` shows `"status":"closed"` and that `closed_at` within 60 seconds. A ticket still inside its 7 days stays `resolved`.
2. On a `closed` ticket, comment, take, and resolve each answer 409 `ticket_closed` with detail `this ticket closed at <closed_at>; nothing on it changes` (RFC 3339 UTC). Reopen answers 409 `reopen_window_ended` with the time the window ended. The ticket and its comments are unchanged afterwards. Show this with a `GET` of each, before and after.
3. On a `resolved` ticket past its 7 days that the job has not reached yet, comment, take, and resolve answer the same 409 `ticket_closed`, with `<closed_at>` being `resolved_at` plus 7 days. Reopen answers the same 409 `reopen_window_ended`. Show this with the stand-in clock moved past the mark between two passes.
4. Closed tickets still appear in `GET /v1/tickets` for the opener and the agent. `GET /v1/tickets/{id}` and `GET /v1/tickets/{id}/comments` on a closed ticket answer 200 for both.
5. The job running twice over the same tickets, or stopped midway and started again, leaves each ticket closed once with the same `closed_at`. Show the first with two passes and the `closed_at` values before and after the second. Show the second with a pass over at least 500 expired tickets, stopped by ending the process during the pass, then a restart. After the restart, every one of them is `closed` with `closed_at` equal to its `resolved_at` plus 7 days (checked with sqlite3).
6. Ctrl+C while a pass runs: the process exits within the 20 second shutdown limit. If a real Ctrl+C cannot be delivered to the process here, say so. Then show the same exit through the shutdown path that `shutdown_requested` feeds, the way the startup and serving task did, with the time from signal to exit.
7. A comment, a take, a resolve, and a reopen inside the window still answer as before.
8. A pass that fails to reach the database logs the cause at error level, and the job makes its next pass on schedule. The process keeps serving.

## Context

You are `implementer-repo`, the only implementer, and you own the whole repository. You do not touch `backlog/`.

From the user's request: "A ticket goes open, in progress, resolved, closed. The person who opened a ticket can reopen it within 7 days of it being resolved; after 7 days it is closed and nothing on it changes. A change that does not make sense is refused with a clear reason." The user ruled on the case where a reopen comes past the window: "Option 1". That means reopen always answers `reopen_window_ended` from the 7 day mark, whether or not the stored status is `closed` yet. Comment, take, and resolve on such a ticket answer `ticket_closed`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." and "Check a file's length with `wc -l` before adding to it." Also from the user: "Never run a docker command here. Git: init on main, signed commits, no push."

Work from the Coder Card of `meganeko-ai-workflows:coding-practices`. Load `meganeko-ai-workflows:git-command` before committing. When every Must is shown in a run, make one signed commit with a Conventional Commit subject. Write no test: the user asked for none. The stand-in clock scratch entry goes under `examples/`, as it did for reopen. Delete it before the lint and the commit.

`ARCHITECTURE.md` binds this task:
- "scheduler | `src/server/scheduler/` | the 60 second tick that triggers ticket closing"
- "scheduler -> tickets"
- "close: the job moves `resolved` to `closed` once 7 days have passed; `closed_at` is `resolved_at` plus 7 days"
- "From the 7 day mark every write is refused, whether or not the status is stored as `closed` yet. The stored status follows within 60 seconds."
- "Status writes are conditional updates on the status that was read"
- "shutdown 20 seconds after Ctrl+C or SIGTERM"
- Times are stored as RFC 3339 UTC text, so a time comparison in SQL goes through `julianday(...)`.

### Change map

- **Responsibility.**
  - `src/server/scheduler/mod.rs` (new): the 60 second tick that calls the closing use case and logs each pass's outcome. `src/server/mod.rs` declares it.
  - `src/services/tickets/lifecycle.rs`: the `Close` arm, and the refusal of writes, now with the time the ticket closed.
  - `src/services/tickets/ticket.rs`: `Ticket::closed_at_time`.
  - `src/services/tickets/service.rs`: `close_expired_tickets`, and `CommentError::TicketClosed` carrying the time.
  - `src/services/tickets/store.rs` and `src/repositories/tickets/mod.rs`: `list_resolved_before`.
  - `src/server/rest/ticket_changes.rs`: `ticket_closed_problem`, the one place the `ticket_closed` detail is written. `comments.rs` calls it.
  - `src/app.rs`: starting the job, and stopping it at shutdown.
- **Dependency.**
  - No new edge, and no new library. The job uses `tokio` only, with no `tokio-util` or other crate.
  - scheduler calls tickets only, never the ticket store or sqlx.
- **Boundary.** The database row becomes a `Ticket` through the existing `decode_ticket`.
- **Seam.** The running binary: its startup, its 60 second tick, and the existing routes.
- **Reuse.**
  - From the tickets service: `update_ticket_status`, `transition`, `TICKET_WINDOW`, `window_end`, and `closed_refusal`.
  - From the ticket store: `decode_ticket`, `format_time`, and `unavailable`.
  - From rest: `response_format_failed`.
  - From `tokio`: `tokio::time::interval` with `MissedTickBehavior::Delay`, and `JoinHandle::abort`.

### Function plan

`src/app.rs`
- In `serve`, after the `TicketService` is built and the agent is provisioned, `let close_job = scheduler::spawn_close_job(tickets.clone());`.
- After `serve_until_shutdown` returns, `close_job.abort();` then `stop_close_job(close_job).await`.
- `async fn stop_close_job(job: JoinHandle<()>)`: a `JoinError` that `is_cancelled()` is the expected end and is not logged. Any other `JoinError` is logged at error level.
- A pass stopped by `abort` is safe to leave halfway. Each close is its own conditional write.

`src/server/scheduler/mod.rs`
- `pub const CLOSE_INTERVAL: Duration = Duration::from_secs(60);`
- `pub fn spawn_close_job(tickets: Arc<TicketService>) -> JoinHandle<()>`: spawns `run_close_job(tickets)`.
- `async fn run_close_job(tickets: Arc<TicketService>)`: `let mut ticks = interval(CLOSE_INTERVAL); ticks.set_missed_tick_behavior(MissedTickBehavior::Delay);`, then loops `ticks.tick().await; log_pass(tickets.close_expired_tickets().await);`. The first tick fires at once, which is the startup pass.
- `fn log_pass(outcome: Result<u32, TicketStoreError>)` has three cases:
  - `Ok(0)` logs at debug.
  - `Ok(closed)` logs at info with `closed`.
  - `Err(cause)` logs at error with the cause.

`src/services/tickets/service.rs`
- `pub async fn close_expired_tickets(&self) -> Result<u32, TicketStoreError>` loops, in call order:
  1. `let now = self.clock.now();`
  2. `let batch = self.store.list_resolved_before(now - TICKET_WINDOW, CLOSE_BATCH_SIZE).await?;`
  3. `let closed = self.close_batch(&batch, now).await?;` and add it to the total.
  4. Stop when `batch.len() < CLOSE_BATCH_SIZE as usize` or `closed == 0`. The second condition keeps a ticket the transition refuses from looping the pass.
  5. Return the total.
- `const CLOSE_BATCH_SIZE: u32 = 100;` sits beside it.
- `async fn close_batch(&self, batch: &[Ticket], now: OffsetDateTime) -> Result<u32, TicketStoreError>`: for each ticket, `lifecycle::transition(ticket, TicketChange::Close, now)`.
  - `Ok(next)` goes to `update_ticket_status(&next, TicketStatus::Resolved)`. `true` counts one closed ticket. `false` logs at warn that the ticket changed during the pass.
  - `Err(refusal)` logs at warn with the ticket id and the refusal.
  - A store error ends the pass with that error.
- `add_comment` replaces its `accepts_writes` check with `lifecycle::write_state`. `WriteState::Closed { closed_at }` gives `CommentError::TicketClosed { closed_at }`.

`src/services/tickets/lifecycle.rs`
- `pub enum WriteState { Accepting, Closed { closed_at: Option<OffsetDateTime> } }`.
- `pub fn write_state(ticket: &Ticket, now: OffsetDateTime) -> WriteState` replaces `accepts_writes`, by status:
  - `Open` and `InProgress` give `Accepting`.
  - `Closed` gives `Closed { closed_at: ticket.closed_at().or_else(|| window_end(ticket)) }`.
  - `Resolved` with `now >= resolved_at + TICKET_WINDOW` gives `Closed { closed_at: window_end(ticket) }`.
  - `Resolved` with no `resolved_at` gives `Closed { closed_at: None }`.
  - Any other `Resolved` gives `Accepting`.
- `TransitionRefusal::Closed` becomes `Closed { closed_at: Option<OffsetDateTime> }`. `take` and `resolve` use `write_state` in place of `accepts_writes`, keeping their order. `closed_refusal` and `reopen_resolved` fill `closed_at` where they give `Closed`.
- `TransitionRefusal` gains `NotYetDue`.
- `TicketChange` gains `Close`, with no actor, since the job is the only caller.
- The `Close` arm in `transition` runs these checks in order:
  1. A status other than `Resolved` gives `WrongStatus { current }`.
  2. No `resolved_at` gives `Closed { closed_at: None }`.
  3. `now < resolved_at + TICKET_WINDOW` gives `NotYetDue`.
  4. Otherwise `Ok(ticket.clone().closed_at_time(resolved_at + TICKET_WINDOW, now))`.

`src/services/tickets/ticket.rs`
- `pub(super) fn closed_at_time(self, closed_at: OffsetDateTime, now: OffsetDateTime) -> Ticket` sets three fields: `status` to `Closed`, `closed_at` to `Some(closed_at)`, and `updated_at` to `now`.

`src/services/tickets/store.rs`
- `fn list_resolved_before(&self, cutoff: OffsetDateTime, limit: u32) -> StoreFuture<'_, Result<Vec<Ticket>, TicketStoreError>>`: tickets with status `resolved` and `resolved_at` at or before `cutoff`, oldest `resolved_at` first.

`src/repositories/tickets/mod.rs`
- One fixed query: `WHERE status = 'resolved' AND julianday(resolved_at) <= julianday(?) ORDER BY resolved_at, id LIMIT ?`, with bound parameters. Rows decode through `decode_ticket`.

`src/server/rest/ticket_changes.rs`
- `pub(super) fn ticket_closed_problem(closed_at: Option<OffsetDateTime>) -> AppError`:
  - `Some(time)` gives `AppError::new(TICKET_CLOSED, format!("this ticket closed at {}; nothing on it changes", time as RFC 3339))`, with a format failure going through `response_format_failed`.
  - `None` gives `TICKET_CLOSED.error()`.
- `change_problem` maps `Refused(TransitionRefusal::Closed { closed_at })` through it.
- `NotYetDue` can't reach a route. It maps to `INTERNAL_ERROR` with an error log, never to a guess at a user answer.
- In `src/server/rest/comments.rs`, `comment_problem` maps `TicketClosed { closed_at }` through `ticket_closed_problem`.

### What Breaks

- A job that runs on a schedule:
  - Overlapping passes can't happen, since there is one task and one loop.
  - A failed pass is logged and the next one runs (Must 8).
  - A stop midway is safe (Must 5).
  - Shutdown waits for nothing (Must 6).
  - The startup pass catches tickets that expired while the process was down.
- Time boundaries: exactly at the mark counts as closed, in both `write_state` and the query (`<=`).
- Lost update under concurrency: each close is a conditional write on `resolved`.
- Unbounded work: each pass reads in batches of `CLOSE_BATCH_SIZE`.

## Report

Answer each Must by number. For each, give the request or command and the full response or output. Give the stand-in clock times used, and for Must 5 the sqlite3 query and its result. For Must 6, say whether a real Ctrl+C reached the process, and give the timing. List the functions, types, and files added or changed, each with its file, and any departure from the plan with its reason. Confirm the `examples/` entry is deleted. Give the commit hash and `git log --show-signature -1`.
