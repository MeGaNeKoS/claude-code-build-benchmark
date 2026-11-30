---
status: done
owner: repo-implementer
depends_on: [E06/S01/T02]
---

# T01 Sign up tests

## Done when

Tests in `tests/accounts/` hold each criterion of E02/S01/T01 through `POST /accounts`: the 201 body with the normalized email; the stored password is a PBKDF2 SHA-256 hash and never the password (read from the database); every `invalid_field` and `invalid_request` refusal, with 12 and 128 code point passwords accepted and 11 and 129 refused; `email_taken` in any letter case; and two concurrent sign ups with the same email give one 201 and one 409.
