---
status: done
owner: implementer-repo
depends_on: [E01/S01/T02]
---

# T01 Sign up

## Done when

- `POST /v1/accounts` with `{"email", "password"}` answers 201 with `id`, `email`, `role` `"customer"`, and `created_at`; the body holds no password or hash.
- The email is stored trimmed and lowercased: signing up as ` Ann@Example.COM ` returns `ann@example.com`.
- Signing up again with the same email in any letter case answers 409 with code `email_taken`.
- An email with no `@`, nothing before or after it, or over 254 characters, and a password under 12 or over 128 characters, answer 400 `request_invalid` with one `errors` entry per bad field naming the field and the rule.
- A body that is not JSON, or is missing a field, answers 400 `request_invalid`.
- The `password_hash` column of the new row starts with `$argon2id$`.
