---
status: done
owner: implementer-repo
depends_on: [E05/S03/T01]
---

# T02 Ticket visibility tests

## Done when

- `tests/tickets/ticket_visibility_positive.rs` and `tests/tickets/ticket_visibility_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- Tests cover every criterion of E03/S01/T02: a customer's list holds only their tickets and the agent's holds all; newest first; the default and maximum `limit`; paging by `next_cursor` with no ticket repeated or skipped and `null` on the last page; 400 `request_invalid` naming `limit` or `cursor` for a bad limit, an undecodable cursor, a cursor naming no ticket, and a cursor naming a ticket outside the caller's view; the read by opener and agent; one 404 body for another customer's ticket and a missing one; and 400 naming `id` for a non UUID id.
