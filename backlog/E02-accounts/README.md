# Accounts

People sign up with email and password, sign in for a 24 hour token, and sign out; repeated failed sign ins for one email are locked out for a window; one admin exists from configuration.

Rests on: the service owns accounts, with no outside identity provider. Passwords are PBKDF2 hashes from the standard library, tokens are random and stored only as SHA-256 hashes, all in SQLite through `repositories/accounts`.
