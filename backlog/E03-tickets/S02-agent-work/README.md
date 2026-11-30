# S02 Agent work

As an agent, I take an open ticket so it is mine to work, and resolve it when it is done.

## Acceptance criteria

- An agent takes an open ticket and it becomes `in_progress`, assigned to that agent.
- An agent resolves an `in_progress` ticket and it becomes `resolved` with the time it was resolved.
- A take or resolve that does not fit the ticket's status is refused with 409 and a reason naming the current status.
- A customer cannot take or resolve a ticket.
