---
status: done
owner: implementer-repo
depends_on: [E02/S01/T02]
---

# T01 Open a ticket

## Done when

- `POST /v1/tickets` with `Authorization: Bearer <token>` and `{"title", "description"}` answers 201 with `id`, `title`, `description`, `status` `"open"`, `opened_by`, `assigned_to` `null`, `created_at`, `updated_at`, `resolved_at` `null`, and `closed_at` `null`.
- Title and description are stored trimmed; a title empty after trimming or over 200 characters, and a description empty after trimming or over 10,000 characters, answer 400 `request_invalid` with one `errors` entry per bad field.
- No `Authorization` header answers 401 `authorization_required`; a malformed, unknown, or expired token answers 401 `authorization_invalid`; both carry `WWW-Authenticate: Bearer`.
- A token from a session whose `expires_at` has passed is refused, shown through a scratch entry with a stand-in clock.
- An agent opening a ticket answers 403 `permission_required`.
