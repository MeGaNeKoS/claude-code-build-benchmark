---
status: done
owner: service-implementer
depends_on: [E05/S03/T01]
---

# Reopen and 7 day window tests

## Done when

- Tests assert every criterion of E03/S03/T03: the owner reopens a resolved ticket and an agent can take it again; each refusal (`ticket_not_resolved` on each state it applies to, `customers_only` for the agent, `404` for another customer, unknown ids, no token) with its `detail`.
- With the clock moved: one second before the 7 day mark the reopen succeeds; at exactly the mark it answers `409 reopen_window_passed` naming the instant the window ended, and the ticket is `closed` afterwards with its assignee and `resolvedAt` kept; a reopen after that answers `409 ticket_closed`.
