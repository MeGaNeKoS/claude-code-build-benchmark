---
status: done
depends_on: [E02/S01/T02]
---

# Accounts store

## Done when

- A migration creates the tables for accounts (unique normalized email, role, password hash, created at), sessions (token hash, account, expiry), and sign-in failures (email, time).
- `repositories/accounts` implements the store the accounts service declares: create account (taken email gives the service's `email taken` error by the unique constraint, not a prior check), find by email, find by ID, emails for a set of IDs, create session, find session by token hash, delete session, record failure, failures since a time, clear failures, delete expired sessions, delete failures older than a time.
- Tests on a temporary SQLite file cover each function, two concurrent sign ups with one email (one wins, one gets `email taken`), and an unknown ID or hash giving the service's not found error.
