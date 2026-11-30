# Open and view tickets

As a customer, I can open a ticket and see my own tickets; as an agent, I can see every ticket.

## Acceptance criteria

- A signed in customer opens a ticket and finds it in their list and by its id, with status `open`.
- A second customer cannot see the first customer's ticket in a list or by id, and the by id answer is the same as for a ticket that does not exist.
- The agent sees both customers' tickets.
- A request without a valid token answers `401` problem+json.
