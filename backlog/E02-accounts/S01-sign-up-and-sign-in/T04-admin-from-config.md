---
status: done
owner: repo-implementer
depends_on: [E02/S01/T02]
---

# T04 Admin from configuration

## Done when

- Starting with no account for `ROOMBOOKING_ADMIN_EMAIL` creates it with `ROOMBOOKING_ADMIN_PASSWORD`, and that account can sign in.
- Starting again with a different `ROOMBOOKING_ADMIN_PASSWORD` leaves the existing admin password unchanged.
- An admin password outside 12 to 128 characters stops startup with a nonzero exit naming the variable.
- An authenticated caller carries whether it is the admin: true only for the account whose email equals the configured admin email. The 403 for everyone else is shown on the first admin route, in E03/S01/T01.
