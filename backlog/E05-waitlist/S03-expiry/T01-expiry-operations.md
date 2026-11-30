---
status: done
depends_on: [E05/S02/T02]
---

# Expiry operations

## Done when

- `services/booking` offers expire started entries, through the waiting entry transition function; `services/accounts` offers purge expired sessions and old failures.
- `repositories/booking` and `repositories/accounts` implement each as one statement or one transaction.
- Service tests with a fixed clock cover an entry starting exactly now (expired), one second later (kept), and a second run changing nothing; store tests cover the same on a temporary SQLite file.
