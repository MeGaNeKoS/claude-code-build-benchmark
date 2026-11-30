---
status: done
owner: implementer-repo
depends_on: [E05/S03/T05]
---

# T06 Concurrent change tests

## Done when

- `tests/tickets/concurrent_changes_positive.rs` and `tests/tickets/concurrent_changes_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- For two takes, two resolves, and two reopens sent at once on one ticket in the status each needs, exactly one answers 200 and the other 409 `ticket_transition_refused`, and a read shows the ticket in the winner's state with the winner's `updated_at`.
- A reopen and a take sent at once on one resolved ticket leave it either `open` with no assignee and no `resolved_at` (the take refused with 409), or `in_progress` with the agent assigned and no `resolved_at` (the take landed after the reopen); never `in_progress` with `resolved_at` set, and never `open` with an assignee.
- Comments sent at once on one ticket all answer 201 and all appear in its comment list.
- Each case repeats at least 20 times in one test run with the same results.
