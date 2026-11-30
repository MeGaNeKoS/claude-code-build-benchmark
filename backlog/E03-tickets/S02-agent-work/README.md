# S02 Agent work

As the agent, I see every ticket, take an open one, and resolve the one I took, and a move that does not fit the ticket's status is refused with a reason I can read.

## Acceptance criteria

- The agent's list holds every customer's tickets.
- Taking an open ticket makes it `in_progress` with the agent as assignee; resolving it makes it `resolved` with `resolved_at` set.
- Taking a ticket that is not open, resolving one that is not in progress, and a customer trying either are refused with the status and code the architecture document gives, and the ticket is unchanged.
