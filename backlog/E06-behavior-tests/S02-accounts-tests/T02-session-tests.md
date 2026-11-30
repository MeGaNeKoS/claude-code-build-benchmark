---
status: done
owner: repo-implementer
depends_on: [E06/S02/T01]
---

# T02 Session tests

## Done when

Tests in `tests/accounts/` hold each criterion of E02/S01/T02 through `POST /sessions`, `DELETE /sessions/current` and a protected route: the token and `expires_at` 24 hours after the stand-in clock; only the token's SHA-256 is stored; wrong password and unknown email give the same 401 body; sign out ends the token; a token is accepted one second before its expiry and refused at it.
