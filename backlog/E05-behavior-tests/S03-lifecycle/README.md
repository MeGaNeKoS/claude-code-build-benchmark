# Lifecycle tests

As the owner of the service, I can run one command and know that a ticket only ever moves through the states its rules allow, that every refused change names its reason and leaves the ticket as it was, that the 7 day rule closes a ticket for good, and that concurrent requests end in one consistent state.

## Acceptance criteria

- `npm test` runs every test in this story against the built program and exits 0.
- Each criterion of E03/S03/T01, E03/S03/T02, E03/S03/T03, and E03/S03/T04 is asserted by a test.
- After every refused change, a later `GET /tickets/:id` shows the ticket exactly as before the request.
- Each test fails when the behavior it covers is removed.
