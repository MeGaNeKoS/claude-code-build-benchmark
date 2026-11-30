---
status: done
owner: repo-implementer
depends_on: [E01/S02/T02]
---

# T01 Sign up

## Done when

- `POST /v1/accounts` with a valid email and password answers 201 with the account id and normalized email, and the new account has the `member` role.
- The email is trimmed and lowercased; `" Ann@Example.COM "` and `"ann@example.com"` are the same account.
- Refused with 422 and the field named: an email that is empty, not a single bare address, or over 254 bytes; a password under 12 or over 128 Unicode characters. A password of 12 multi byte characters is accepted.
- Refused with 409 `email_taken`: an email already registered, in any case.
- Refused with 400: a body that is not JSON, or has unknown fields.
- The stored password is a PBKDF2 SHA-256 hash with its salt and iteration count, never the password, shown by reading the row.
- At most 4 password hashes run at once across the process, shown by a test of the hashing limit.
