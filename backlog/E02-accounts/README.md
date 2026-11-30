# E02 Accounts

People have accounts with an email and a password, sign in for a token, and one agent account comes from config.

Passwords are stored as Argon2id hashes. A signed in caller holds an opaque random bearer token; the database stores only its SHA-256 digest, with an expiry 24 hours after issue.
