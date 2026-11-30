---
status: done
owner: service-implementer
depends_on: [E05/S01/T02]
---

# Sign in and session tests

## Done when

- Tests assert every criterion of E02/S01/T02 through `POST /auth/signin`: a valid sign in returns a token that authenticates a later request; a wrong password and an unknown email both answer `401 invalid_credentials` with the same body apart from `request_id`; field rules answer `400 request_invalid`.
- The sign in limit: five failures for one email inside its window lock it with `429 too_many_attempts` and `Retry-After`, the right password included; moving the clock past the window lets it sign in again; another email is not locked.
- A token stops authenticating at the end of its lifetime (clock moved to it) and still works one second before.
