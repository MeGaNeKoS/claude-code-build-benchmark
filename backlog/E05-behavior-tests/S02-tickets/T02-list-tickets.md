---
status: done
owner: service-implementer
depends_on: [E05/S02/T01]
---

# List tests

## Done when

- Tests assert every criterion of E03/S01/T02: a customer lists only their own tickets and the agent lists every ticket; the order, the default and the largest page size, and following the cursor through every page returns each ticket exactly once.
- A bad `limit`, or a cursor the service did not issue, answers `400 request_invalid`.
