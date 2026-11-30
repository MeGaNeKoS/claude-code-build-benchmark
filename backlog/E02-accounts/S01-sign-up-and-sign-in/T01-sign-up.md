---
status: done
owner: roombooking-implementer
depends_on: [E01/S02/T01]
---

# Sign up

## Done when

- `POST /accounts` with `email` and `password` answers 201 with the account id and email, and the account can later sign in.
- The email is stored lowercased; signing up again with any casing of it is refused 409 `email_taken`.
- An email `net/mail` does not parse as a bare address, or longer than 254 bytes, is refused 422 `invalid_email`.
- A password under 12 or over 128 Unicode code points is refused 422 `password_length`.
- A malformed JSON body or a missing field is refused 400 naming the field.
- The stored password is a PBKDF2 SHA-256 hash with the parameters in the Accounts decisions, never the password.
- Hashing runs at most as many at once as the machine has CPUs.
