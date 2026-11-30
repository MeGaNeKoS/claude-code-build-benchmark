---
status: done
owner: repo-implementer
depends_on: [E06/S02/T03]
---

# T04 Admin account tests

## Done when

Tests in `tests/accounts/` hold each criterion of E02/S01/T04: the configured admin can sign in and reach an admin route (`POST /rooms` 201) where another account gets 403 `forbidden`; a second program on the same database with a different admin password leaves the first password working and the new one refused.
