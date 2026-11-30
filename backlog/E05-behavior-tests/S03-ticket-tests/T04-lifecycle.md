---
status: done
owner: implementer-repo
depends_on: [E05/S03/T03]
---

# T04 Lifecycle tests

## Done when

- `tests/tickets/lifecycle_positive.rs` and `tests/tickets/lifecycle_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- A test walks one ticket through open, take, resolve, reopen, take, and resolve, and after each step a read shows the status, `assigned_to`, `resolved_at`, `closed_at`, and `updated_at` that E03/S02/T01, E03/S02/T02, and E03/S03/T01 give.
- Tests cover every refusal those three tasks name, inside the 7 days, each with its code and the exact `detail`: take, resolve, and reopen on each status they refuse with `ticket_transition_refused`; a customer taking or resolving and the agent reopening with `permission_required`; another customer's ticket and a missing one with the same 404; and a non UUID id with 400. A read after each refusal shows the ticket unchanged.
