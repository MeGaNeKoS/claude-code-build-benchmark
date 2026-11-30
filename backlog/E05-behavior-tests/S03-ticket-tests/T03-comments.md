---
status: done
owner: implementer-repo
depends_on: [E05/S03/T02]
---

# T03 Comment tests

## Done when

- `tests/tickets/comments_positive.rs` and `tests/tickets/comments_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- Tests cover every criterion of E03/S01/T03: the 201 body for the opener and the agent with the right `author_role`; the trimmed body and its length rule; oldest first with paging by the ticket list's rules and a cursor from another ticket refused; one 404 body for another customer's ticket and a missing one, both to post and to read; and the ticket's `updated_at` moved to the comment's `created_at` with its status unchanged, on `open`, `in_progress`, and `resolved` tickets.
