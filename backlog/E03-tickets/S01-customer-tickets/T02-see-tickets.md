---
status: done
owner: implementer-repo
depends_on: [E03/S01/T01]
---

# T02 See tickets

## Done when

- `GET /v1/tickets` for a customer returns only tickets they opened; for an agent it returns every ticket.
- The list is newest first, as `{"items": [...], "next_cursor": ...}`; `limit` defaults to 50 and is at most 100; `next_cursor` passed back as `cursor` returns the next page with no ticket repeated or skipped, and is `null` on the last page.
- A `limit` outside 1 to 100 or a cursor the service did not issue answers 400 `request_invalid`.
- `GET /v1/tickets/{id}` returns the ticket to its opener and to an agent.
- Another customer's ticket and a ticket that does not exist both answer 404 `not_found` with the same `detail`.
- An `id` that is not a UUID answers 400 `request_invalid`.
