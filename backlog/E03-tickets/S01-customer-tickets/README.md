# S01 Customer tickets

As a signed in customer, I open a ticket with a title and a description, see the tickets I opened, and comment on one, and nobody else's tickets are visible to me.

## Acceptance criteria

- Every ticket and comment endpoint needs a valid bearer token; a missing, malformed, unknown, or expired one gets 401 with `WWW-Authenticate: Bearer`.
- A customer opens a ticket and it starts `open` with no assignee.
- A customer's list holds only their tickets, newest first, paginated; another customer's ticket is 404 to them.
- The opener and the agent comment on a ticket, and its comments list oldest first, paginated.
