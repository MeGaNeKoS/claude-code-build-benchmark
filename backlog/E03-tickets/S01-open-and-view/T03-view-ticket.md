---
status: done
owner: service-implementer
depends_on: [E03/S01/T01]
---

# View one ticket

## Done when

- `GET /tickets/:id` with the owner's token answers `200` with the ticket and its `comments` array, oldest first.
- With the agent's token it answers `200` for any customer's ticket.
- With another customer's token it answers `404 not_found`, the same body (apart from `request_id`) as for a random UUID that names no ticket.
- An id that is not a UUID answers `404 not_found` too.
- Without a valid token: `401`.
