---
status: done
owner: service
depends_on: [E01/S01/T01]
---

# T01 Sign up

## Done when

- A migration adds the `users` table; a fresh database and a database from E01 both reach it at startup.
- `POST /accounts {"email": "Ana@Example.com", "password": "<12+ chars>"}` answers 201 with `id`, `email` `ana@example.com`, `role` `customer`, and `created_at` in RFC 3339 UTC; the stored password is an scrypt hash, not the password.
- The same email again, in any letter case, answers 409 `email_taken`.
- An invalid email, a password of 11 characters, one of 129 characters, a missing field, and a body that is not JSON each answer 400 `request_invalid` with the offending field in `errors`.
- With more sign ups at once than the hash bound allows, at most 4 hashes run together, and a request that waits past 10 seconds gets 503 `server_busy`.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
