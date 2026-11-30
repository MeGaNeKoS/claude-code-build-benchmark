# S01 Accounts tests

As the maintainer, I can run one command and know that sign up, sign in, bearer tokens, the sign in failure bound, agent seeding, and startup refusals behave as the architecture document's Accounts and Runtime defaults state, through the HTTP API and the process entry.

## Done when

- The accounts tests pass on the built code, or each failure is filed as a defect task with its output.
- Each test observes something different with its behavior missing, as its brief states.
- `ruff check .` and `mypy --strict ticketdesk` pass; each task is one signed commit.
