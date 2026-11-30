---
status: done
owner: roombooking-implementer
depends_on: [E02/S01/T01]
---

# Sign in, signed requests, sign out

## Done when

- `POST /sessions` with the right email and password answers 201 with `token` and `expires_at`, 24 hours after sign in.
- A wrong password and an unknown email both answer 401 `invalid_credentials`, after a password hash in both cases.
- Only the SHA-256 hash of the token is stored.
- A route that needs a signed in caller answers 401 `unauthenticated` without a token, with an unknown token, and with an expired one, and serves the request with a valid one.
- `DELETE /sessions/current` answers 204 and the token stops working; other tokens of the same account keep working.
