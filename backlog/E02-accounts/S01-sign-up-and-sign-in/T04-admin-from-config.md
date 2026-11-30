---
status: done
owner: roombooking-implementer
depends_on: [E02/S01/T02]
---

# Admin from config

## Done when

- At startup, with no account for `ROOMBOOKING_ADMIN_EMAIL`, one is created with the admin role and `ROOMBOOKING_ADMIN_PASSWORD`, and it can sign in.
- With an account for that email already present, it gets the admin role and its password is unchanged.
- An admin email or password that breaks the sign up rules stops startup with exit code 1 naming the variable.
- Exactly one account has the admin role after startup.
