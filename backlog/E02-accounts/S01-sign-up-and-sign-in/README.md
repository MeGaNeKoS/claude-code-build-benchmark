# S01 Sign up and sign in

As a person, I can create an account, sign in for a token that works for 24 hours, use it on every other route, and sign out. As the operator, I get one admin from configuration, and an attacker guessing passwords for one email is stopped after 5 failures in 15 minutes.

## Acceptance criteria

- Sign up with a valid email and a password of 12 to 128 characters creates an account; anything else is refused with a reason.
- Sign in with the right password returns a token valid for 24 hours; the stored session holds only the token's hash.
- Every route except sign up, sign in, health and readiness answers 401 without a valid token.
- Sign out makes the token stop working at once.
- After 5 failed sign ins for one email within 15 minutes, sign in for that email is refused, even with the right password, until the window passes.
- The configured admin account exists after startup and is the only account admin routes accept.
