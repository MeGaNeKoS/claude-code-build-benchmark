---
status: done
owner: service
depends_on: [E02/S01/T01]
---

# T02 Sign in

## Done when

- A migration adds the `sessions` table.
- `POST /sessions` with a signed up email, in any letter case, and its password answers 201 with `token`, `token_type` `Bearer`, and `expires_at` 24 hours after the request; the database holds only the token's SHA-256.
- A wrong password and an unknown email both answer 401 `invalid_credentials` with `WWW-Authenticate: Bearer`, identical bodies apart from the request id, and response times within the same range over 20 tries each.
- After five failed sign ins for one email within 15 minutes, the next sign in for that email, even with the right password, answers 429 `rate_limited`; another email is unaffected; after the 15 minutes pass it signs in again (shown with a stand in clock through a scratch entry).
- A malformed body answers 400 `request_invalid`.
- Signing in deletes that user's expired sessions.
- `ruff check` and `mypy --strict` pass; the work is one signed commit.
