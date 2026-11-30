---
status: done
owner: service-implementer
depends_on: [E01/S01/T02]
---

# Sign up

## Done when

- `POST /auth/signup {"email":" Ana@Example.com ","password":"<12 chars>"}` answers `201` with `{id, email:"ana@example.com", role:"customer", createdAt}` and no password or hash in the body.
- The stored password is a scrypt hash, not the password.
- The same email again, in any case, answers `409 email_taken`.
- A missing or invalid email, an email over 254 characters, a password under 12 or over 128 characters, a missing field, or a non-object body each answer `400 request_invalid` with one entry per bad field in `errors`.
- With more than 4 hashes running and 100 waiting, a further sign up answers `503 overloaded` with `Retry-After: 1` (shown through a scratch entry with a slowed hasher).
- The password never appears in the log.
