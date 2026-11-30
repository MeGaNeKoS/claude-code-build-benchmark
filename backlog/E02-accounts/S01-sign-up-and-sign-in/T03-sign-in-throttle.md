---
status: done
owner: repo-implementer
depends_on: [E02/S01/T02]
---

# T03 Sign in throttle

## Done when

- After 5 failed sign ins for one email within 15 minutes, the next sign in for that email, with the correct password too, answers 429 `too_many_attempts` with a `Retry-After` header in seconds.
- Moving the test clock until the oldest of those 5 failures is 15 minutes old lets the correct password sign in again.
- Failures spread over more than 15 minutes never block.
- An unknown email is counted and blocked the same way, with the same answers as a registered one.
- A successful sign in clears that email's failures: 4 failures, a success, then 4 more failures do not block.
- Failures for one email do not affect another email.
- Failures survive a restart: building the program again on the same database file keeps the block.
