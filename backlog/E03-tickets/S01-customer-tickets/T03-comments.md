---
status: done
owner: implementer-repo
depends_on: [E03/S01/T02]
---

# T03 Comments

## Done when

- `POST /v1/tickets/{id}/comments` with `{"body"}` from the opener or an agent answers 201 with `id`, `ticket_id`, `author_id`, `author_role`, `body`, and `created_at`.
- The body is stored trimmed; empty after trimming or over 5,000 characters answers 400 `request_invalid`.
- `GET /v1/tickets/{id}/comments` returns the comments oldest first, paged with `limit` and `cursor` by the same rules as the ticket list.
- Another customer commenting on or reading the comments of a ticket that is not theirs gets the same 404 as for a ticket that does not exist.
- A comment changes the ticket's `updated_at` and leaves its status as it was.
