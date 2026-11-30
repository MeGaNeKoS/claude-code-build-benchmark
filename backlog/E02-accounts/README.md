# Accounts

People sign up with an email and a password and sign in for a token; one agent account exists from config.

Architecture: opaque bearer tokens stored as SHA-256 hashes with a 24 hour life, passwords hashed with scrypt under a concurrency bound, all owned by the accounts service.
