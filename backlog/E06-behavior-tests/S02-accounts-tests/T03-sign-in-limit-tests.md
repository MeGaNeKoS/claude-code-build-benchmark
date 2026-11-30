---
status: done
owner: repo-implementer
depends_on: [E06/S02/T02]
---

# T03 Sign in limit tests

## Done when

Tests in `tests/accounts/` hold each criterion of E02/S01/T03 through `POST /sessions`, with the stand-in clock: the sixth attempt after 5 failures is 429 even with the right password; the lock lifts exactly when the oldest failure passes 15 minutes; an email with no account is limited the same way; success clears the count; another email is unaffected; the count survives a second program built on the same database file. With 10 concurrent wrong passwords for one email, no more than 5 answer 401 and the rest 429.
