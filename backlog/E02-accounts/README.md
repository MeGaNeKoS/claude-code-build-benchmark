# Accounts

People sign up with email and password, sign in for a token, and sign out. One admin comes from config. Repeated failed sign ins for one email are locked out for a while.

Rests on: the service owns accounts; passwords hashed with PBKDF2 from the standard library; tokens random, stored only as their SHA-256 hash, 24 hours; no outside identity provider.
