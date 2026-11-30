# S02 Ticket tests

As the maintainer, I can run one command and know that opening, viewing, listing, commenting, every status change and every refusal of one, the 7 day reopen window, and concurrent requests leave every ticket in the state the architecture document's Tickets defaults state, through the HTTP API.

## Done when

- The ticket tests pass on the built code, or each failure is filed as a defect task with its output.
- Each test observes something different with its behavior missing, as its brief states.
- `ruff check .` and `mypy --strict ticketdesk` pass; each task is one signed commit.
