---
status: done
owner: repo-implementer
depends_on: [E02/S01/T02]
---

# T03 Failed sign in limit

## Done when

- After 5 failed sign ins for one email within 15 minutes, the next sign in for that email, with the right password too, answers 429 `sign_in_locked`.
- The lock lifts once the oldest of those 5 failures is more than 15 minutes old, shown with a stand in clock.
- Failures for an email with no account count the same way and get the same answers.
- A successful sign in clears that email's failures.
- Failures for one email do not affect sign in for another.
- The count survives a restart of the service.
