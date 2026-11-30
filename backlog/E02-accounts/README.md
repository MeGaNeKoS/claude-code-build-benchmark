# E02 Accounts

People sign up with an email and a password, sign in for a token that lasts 24 hours, and sign out. One admin comes from the configuration. Guessing passwords is bounded per email.

Decision: the service owns accounts. Passwords are hashed with PBKDF2 SHA-256 from the standard library; tokens are random, stored only as their SHA-256 hash; sign in failures are stored per email.
