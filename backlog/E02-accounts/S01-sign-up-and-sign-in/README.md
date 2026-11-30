# Sign up and sign in

As a person, I can create an account, sign in to get a token that the other routes accept, and sign out to end it.

## Acceptance criteria

- `POST /v1/accounts` with a valid email and a 12 to 128 character password creates a member account (201); a taken email is 409 `email_taken`; a bad email or password length is 422 naming the field.
- `POST /v1/sessions` with the right password returns a token valid 24 hours; the database holds only its SHA-256 hash and the password only as a PBKDF2 hash.
- A route needing a token answers 401 with no token, an unknown token, an expired token, or a signed out token.
- `DELETE /v1/sessions/current` ends that token's session only; other sessions of the same account still work.
- A wrong password and an unknown email both get 401 `invalid_credentials`.
- After 5 failed sign ins for one email within 15 minutes, every sign in for it, the right password included, is 429 `sign_in_locked` with `Retry-After`, until the oldest of those failures is 15 minutes old; then the right password works.
- A non-admin calling an admin route gets 403.
