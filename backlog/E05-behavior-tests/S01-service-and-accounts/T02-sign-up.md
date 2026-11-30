---
status: done
owner: service-implementer
depends_on: [E05/S01/T01]
---

# Sign up tests

## Done when

- Tests assert every criterion of E02/S01/T01 through `POST /auth/signup`: a valid sign up and what it returns; each field rule refused with `400 request_invalid` and the field's error; an email already taken, in any form the email rules treat as equal, refused `409 email_taken`.
- More hash requests than the hashing bound holds at once answer `503 overloaded` with `Retry-After`. This test is marked slow so the ordinary run skips it, and it passes when run on its own.
