---
status: done
owner: service
depends_on: [E03/S01/T01]
---

# T02 Comments

## Done when

- A migration adds the `comments` table.
- The opener's and the agent's `POST /tickets/{id}/comments {"body"}` each answer 201 with `id`, `ticket_id`, `author_id`, `body` trimmed, and `created_at`.
- `GET /tickets/{id}/comments` for the opener and the agent lists the comments oldest first, with the same `limit` and `cursor` rules as the ticket list.
- Another customer's comment or comment list on that ticket, and either on an id that does not exist, answer the same 404 `not_found`.
- An empty or whitespace only body, a 5001 character body, and a missing field answer 400 `request_invalid` naming the field.
- No token answers 401 with `WWW-Authenticate: Bearer`.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
