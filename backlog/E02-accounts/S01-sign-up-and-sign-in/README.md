# S01 Sign up and sign in

As a customer, I sign up with my email and a password, then sign in and get a token to use on every other request.

## Acceptance criteria

- A new email and a valid password create a customer account.
- Signing in with the right email and password returns a bearer token and its expiry.
- A wrong password and an unknown email get the same answer.
- A refused sign up or sign in says why in the problem body, without revealing a password or a hash.
