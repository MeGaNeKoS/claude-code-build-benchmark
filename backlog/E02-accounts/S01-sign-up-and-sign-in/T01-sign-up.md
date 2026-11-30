---
status: done
owner: repo-implementer
depends_on: [E01/S01/T02]
---

# T01 Sign up

## Done when

- The `migrations` package embeds the SQL migration files, and startup applies every pending one through goose before serving; the first migration creates the accounts table, has a down step, and goose's version table exists after startup. A migration that fails stops startup with exit 1 and a log line.
- `POST /accounts` with `{"email","password"}` answers 201 with the account id and the normalized email.
- The stored password is a PBKDF2 SHA-256 hash with its salt and parameters, never the password.
- An email that does not parse, or is over 254 characters, is refused 400 `invalid_field` naming `email`.
- A password under 12 or over 128 code points is refused 400 `invalid_field` naming `password`; 12 and 128 are accepted.
- An email already registered, in any letter case, is refused 409 `email_taken`.
- A body that is not JSON, has unknown fields, or misses a field is refused 400 `invalid_request`.
- No more hashes run at once than `GOMAXPROCS`.
