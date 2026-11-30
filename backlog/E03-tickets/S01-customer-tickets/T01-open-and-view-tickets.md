---
status: done
owner: service
depends_on: [E02/S01/T03]
---

# T01 Open and view tickets

## Done when

- A migration adds the `tickets` table.
- `POST /tickets`, `GET /tickets`, and `GET /tickets/{id}` with no `Authorization` header, a non Bearer scheme, an unknown token, or a token past its expiry (shown with a stand in clock through a scratch entry) answer 401 `authorization_required` or `authorization_invalid`, with `WWW-Authenticate: Bearer`.
- A customer's `POST /tickets {"title", "description"}` answers 201 with `id`, `title`, `description`, `status` `open`, `owner_id`, `assignee_id` null, `created_at`, `updated_at`, `resolved_at` null, and `closed_at` null; surrounding whitespace is trimmed.
- An empty or whitespace only title, a 201 character title, an empty description, a 10001 character description, and a missing field each answer 400 `request_invalid` naming the field.
- The agent's `POST /tickets` answers 403 `permission_required`.
- A customer's `GET /tickets` lists only their own tickets, newest first; with 3 tickets and `limit=2` the first page holds 2 and a `next_cursor`, and that cursor gives the last one with `next_cursor` null; `limit=0`, `limit=101`, and a cursor that is not an id answer 400 `request_invalid`.
- A customer's `GET /tickets/{id}` for their own ticket answers 200; for another customer's ticket, and for an id that does not exist, it answers the same 404 `not_found`.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
