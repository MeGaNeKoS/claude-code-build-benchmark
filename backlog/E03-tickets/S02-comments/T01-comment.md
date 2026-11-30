---
status: done
owner: service-implementer
depends_on: [E03/S01/T03]
---

# Comment on a ticket

## Done when

- `POST /tickets/:id/comments {"body"}` with the owner's token answers `201 {id, ticketId, authorId, authorRole:"customer", body, createdAt}`, body trimmed; with the agent's token, `authorRole:"agent"`.
- `GET /tickets/:id` then lists both comments oldest first, and the ticket's `updatedAt` moved to the last comment's time.
- Another customer's token, a random UUID, or a non UUID id answers `404 not_found`, the same body apart from `request_id`.
- An empty or whitespace body, a body over 5,000 characters, or a missing field answers `400 request_invalid` with field `errors`.
- Without a valid token: `401`.
