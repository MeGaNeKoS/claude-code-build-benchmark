---
status: done
owner: service-implementer
depends_on: [E02/S01/T01]
---

# Sign in

## Done when

- `POST /auth/signin` with a registered email (any case) and its password answers `200 {token, expiresAt}`, `expiresAt` 24 hours after now; the sessions table holds the token's SHA-256 hash, never the token.
- A wrong password and an unknown email both answer `401 invalid_credentials` with the same body apart from `request_id`, with `WWW-Authenticate: Bearer`, and their response times differ by less than the time of one hash.
- After 5 failed sign ins for one email within 15 minutes, the next answers `429 too_many_attempts` with `Retry-After`, even with the right password; another email is unaffected; after the window, sign in works again (window end shown through a scratch entry with a stand-in clock).
- A bad body answers `400 request_invalid` with field `errors`.
- The overload bound of sign up applies here too: past it, `503 overloaded`.
- The password and the token never appear in the log.
