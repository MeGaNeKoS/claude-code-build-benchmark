---
status: done
owner: roombooking-implementer
depends_on: [E02/S01/T02]
---

# Sign in failure limit

## Done when

- After 5 failed sign ins for one email within 15 minutes, the next sign in for that email is refused 429 `sign_in_locked` with `Retry-After` in seconds, even with the right password, and without checking it.
- A refused attempt while locked does not count as a failure.
- Once the oldest of those failures is 15 minutes old, sign in is checked again.
- An unknown email is limited the same way as a known one.
- A successful sign in clears that email's failures.
- Failures are kept in the database, so a restart does not clear them.
