# S01 Customer tickets

As a customer, I open a ticket with a title and a description, comment on it, and see my own tickets and nobody else's. As an agent, I see every ticket.

## Acceptance criteria

- A signed in customer opens a ticket and it starts `open`.
- A customer's list holds only their own tickets; an agent's list holds every ticket.
- A customer asking for another customer's ticket gets the same answer as for a ticket that does not exist.
- The opener and agents comment on a ticket and read its comments in order.
- A request without a valid token is refused with 401.
