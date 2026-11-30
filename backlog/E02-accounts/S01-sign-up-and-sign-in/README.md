# Sign up and sign in

As a person, I can create an account, sign in for a token that signs my requests for 24 hours, and sign out. As the operator, I get one admin account from config.

## Acceptance criteria

- Sign up with a valid email and a 12 to 128 character password creates an account; a taken email, a bad email, and a password out of range are refused with distinct codes.
- Sign in with the right password returns a token and its expiry; the token signs requests until it expires 24 hours later or is signed out.
- A wrong password and an unknown email get the same answer.
- After 5 failures for one email within 15 minutes, sign in for that email is refused with 429 until the oldest of them is 15 minutes old.
- At startup the admin account from config exists and has the admin role.
- No password and no token is stored in plain form.
