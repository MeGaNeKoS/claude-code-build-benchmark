---
status: done
owner: service-implementer
depends_on: [E05/S02/T03]
---

# Take and resolve tests

## Done when

- Tests walk a ticket `open`, `in_progress`, `resolved`, `open` (reopen), `in_progress`, `resolved`, asserting `status`, `assigneeId`, `resolvedAt`, and `updatedAt` at each step, in the response and in `GET /tickets/:id`.
- Tests assert every refusal of E03/S03/T01 and E03/S03/T02 with its status, `code`, and `detail`: take on each state other than `open`; resolve on each state other than `in_progress`; a customer taking or resolving; an agent who is not the assignee resolving (a second agent account is set up in the test database, since no request creates one); another customer's ticket; unknown ids; no token; and the order of checks those tickets give.
