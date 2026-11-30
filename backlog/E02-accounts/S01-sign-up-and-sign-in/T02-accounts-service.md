---
status: done
depends_on: [E01/S01/T05]
---

# Accounts service

## Done when

- `services/accounts` holds the email rule, the password rule, PBKDF2 hashing and verification, token generation and hashing, and the throttle rule, each as named constants and functions with the values in `ARCHITECTURE.md` (Accounts).
- `Service` offers sign up, sign in, sign out, authenticate a token into a `Caller` (account ID, email, role), and emails for a set of account IDs, taking its store and clock as constructor parameters.
- Sign in for an unknown email runs one hash against a fixed dummy, so the work matches a wrong password.
- At most as many hashes run at once as there are CPUs; a caller whose context ends while waiting gets a busy error, shown by a test with the limit reached.
- Every product error is a typed error of this package; table tests with a fake store and fixed clock cover each rule's positive and negative rows, token expiry at exactly 24 hours, and the lock window edges (4 failures allowed, the 5th locks, unlocked when the oldest failure turns 15 minutes old).
