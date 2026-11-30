# S01 Sign up and sign in

As a person, I create an account, sign in for a token, use it on every other route, and sign out. As the operator, I set the one admin's email and password in the configuration.

## Acceptance criteria

- Sign up, sign in, `GET /v1/me`, and sign out work end to end, and no password or token is stored in plain text.
- An expired, signed out, or unknown token is refused with 401.
- Five failed sign ins for one email in 15 minutes block that email until the window passes.
- The configured admin exists after startup with the configured password, and no other account is admin.
