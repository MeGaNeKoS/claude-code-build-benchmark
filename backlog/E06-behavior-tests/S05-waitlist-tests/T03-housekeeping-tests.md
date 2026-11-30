---
status: done
owner: repo-implementer
depends_on: [E06/S05/T02]
---

# T03 Housekeeping tests

## Done when

Tests in `tests/housekeeping/` hold each criterion of E03/S03/T03 by running the program's housekeeping job as `cmd/roombooking` starts it, with the stand-in clock and a job timer the test fires: the startup run and a run at the next boundary expire waiting entries whose slot started (and leave later ones waiting), delete sessions past expiry (the token then 401, a live one still accepted) and sign in failures older than 15 minutes (the email then able to fail 5 times again); a repeated run changes nothing; promoted and skipped entries stay as they are; the wait asked of the timer is the time to the next local hour boundary, also across both DST changes; the job ends when its context is cancelled.
