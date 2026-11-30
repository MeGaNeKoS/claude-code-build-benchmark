---
status: done
owner: repo-implementer
depends_on: [E02/S01/T01]
---

# T02 Sign in and sign out

## Done when

- `POST /v1/sessions` with a registered email, in any case, and its password answers 201 with a token and its expiry, 24 hours after the clock's now.
- A wrong password and an unknown email both answer 401 `invalid_credentials` with identical bodies, and an unknown email still runs one password hash.
- `GET /v1/me` with `Authorization: Bearer <token>` answers 200 with id, email, and role.
- `GET /v1/me` answers 401 with a `WWW-Authenticate: Bearer` header for: no header, a header not of the bearer form, an unknown token, and a token whose 24 hours have passed on the test clock.
- `DELETE /v1/sessions/current` answers 204, and the same token then answers 401; another token of the same person keeps working.
- The sessions table holds only the token's SHA-256 hash, shown by reading the row.
- A person's expired sessions are deleted at their next sign in.
