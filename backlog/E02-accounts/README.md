# E02 Accounts

People sign up with an email and a password and sign in for a token that identifies them on every later request; the one agent account exists from the first start.

Decision: passwords are stored as stdlib scrypt hashes; tokens are opaque random strings whose SHA-256 is stored in `sessions` with a 24 hour expiry; roles are `customer` and `agent`, and only config creates the agent.
