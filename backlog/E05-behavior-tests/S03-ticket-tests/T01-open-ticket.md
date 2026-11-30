---
status: done
owner: implementer-repo
depends_on: [E05/S02/T04]
---

# T01 Open ticket tests

## Done when

- `tests/tickets/open_ticket_positive.rs` and `tests/tickets/open_ticket_negative.rs` exist, and `cargo test --test tickets` passes in the foreground.
- Tests cover the criteria of E03/S01/T01 other than authentication (held by E05/S02/T03): the 201 body with every field and its starting value, title and description stored trimmed, each length rule at and past its limit with one `errors` entry per bad field, and the agent's 403 `permission_required` with no ticket stored.
