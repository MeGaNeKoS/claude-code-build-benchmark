---
status: done
owner: roombooking-implementer
depends_on: [E03/S04/T01]
---

# Promotion on a freed seat

## Done when

- A cancel, or a reschedule out of a slot, promotes the earliest `waiting` entry for that room and slot in the same transaction: the entry becomes `promoted` and its owner gets a confirmed booking there, created at the promotion time, listed in `GET /me/bookings`.
- A waiter who holds a confirmed booking for that hour in any room becomes `skipped` and leaves their list; the next waiter is tried, until one is promoted or none is left.
- Entries for slots that have started are never promoted.
- Simultaneous cancels in one slot promote distinct waiters, one per freed seat, and never exceed capacity.
- If the promotion fails, the cancel or reschedule that triggered it does not happen either.
