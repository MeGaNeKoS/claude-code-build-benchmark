---
status: done
owner: implementer-repo
depends_on: [E02/S01/T01]
---

# T02 Sign in

## Done when

- `POST /v1/sessions` with a signed up email and its password answers 201 with `token` and `expires_at`, an RFC 3339 UTC time 24 hours after issue.
- The token is at least 32 random bytes, base64url encoded, and the sessions table holds its SHA-256 digest, never the token.
- A wrong password and an unknown email both answer 401 `invalid_credentials` with the same body apart from `request_id` and `instance`, and the two take time within 50 ms of each other over 20 tries each.
- After 5 failed sign ins for one email within 15 minutes, the next sign in for that email answers 429 `rate_limited` with `Retry-After`, even with the right password, until 15 minutes after the first of those failures; other emails are unaffected.
- With 20 sign ins sent at once, no more than 4 password checks run at the same time, and a sign in that waits more than 8 seconds for its turn answers 503 `service_busy`.
- Signing in deletes that account's expired sessions.
