# Admin bootstrap

As the operator, I set the admin's email and password in configuration, and that account is the one admin every time the service starts.

## Acceptance criteria

- Starting with an admin email that has no account creates it as admin with the configured password.
- Starting with an admin email that has an account sets its password from config and makes it admin.
- Any other account holding the admin role becomes a member at startup.
- An admin password that fails the password rule stops startup with a nonzero exit naming the variable.
- The admin signs in like anyone and reaches admin routes.
