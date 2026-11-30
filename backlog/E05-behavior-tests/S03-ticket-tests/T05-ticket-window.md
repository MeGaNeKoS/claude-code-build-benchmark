---
status: done
owner: implementer-repo
depends_on: [E05/S03/T04]
---

# T05 Ticket window tests

## Done when

- `tests/tickets/ticket_window_positive.rs` and `tests/tickets/ticket_window_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- A ticket resolved less than 7 days ago, dated so in the database, accepts a comment and a reopen.
- On a `resolved` ticket dated 7 days or more ago that the close job has not reached, comment, take, and resolve answer 409 `ticket_closed` with the time it closed, and reopen answers 409 `reopen_window_ended` with the time the window ended, as E03/S03/T02 gives. The ticket and its comments read back unchanged.
- A process started on a database holding such a ticket closes it: a read shows `closed` with `closed_at` equal to `resolved_at` plus 7 days, while a ticket inside its 7 days stays `resolved`. The same refusals then hold on the `closed` ticket, and it still appears in the opener's and the agent's lists and reads with its comments.
- A second start leaves every closed ticket's `closed_at` and `updated_at` as they were.
- A test marked slow shows that a running process closes a ticket dated past its 7 days within 70 seconds, without a restart.
