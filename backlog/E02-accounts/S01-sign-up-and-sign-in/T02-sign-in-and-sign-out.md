---
status: done
owner: repo-implementer
depends_on: [E02/S01/T01]
---

# T02 Sign in, authenticated requests, sign out

## Done when

- `POST /sessions` with the right email and password answers 201 with `token` and `expires_at` 24 hours later.
- The sessions table holds the SHA-256 of the token, never the token.
- A wrong password and an unknown email both answer 401 `invalid_credentials` with the same body, and take the same time within the noise of a hash.
- `DELETE /sessions/current` with a valid token answers 204, and the same token then answers 401.
- `DELETE /sessions/current` with no `Authorization` header, a malformed one, an unknown token, or a token past its expiry (shown with a stand in clock) answers 401 `unauthenticated`. The same check guards every protected route added later.
