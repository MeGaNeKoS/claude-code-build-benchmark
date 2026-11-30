---
status: done
depends_on: [E05/S01/T01]
---

# T02 Promotion on cancel and reschedule

## Done when

- Cancelling a booking in a full slot with waiters makes the earliest waiter's entry a confirmed booking for that slot: it appears in their `GET /v1/me/bookings` and is gone from their `GET /v1/me/waitlist`.
- Rescheduling a booking out of a full slot with waiters promotes the same way.
- A waiter already holding a confirmed booking for that hour, in any room, is skipped and their entry deleted, and the next waiter is promoted; when every waiter is skipped, the seat stays free.
- With no waiters, the seat stays free.
- Concurrent cancels in one slot promote distinct waiters in line order, and the slot never holds more confirmed bookings than its capacity.
- A cancel or reschedule whose promotion fails leaves nothing changed: the booking is still confirmed and the entry still waits. This case is tested at the function that owns the transaction, since no route can cause it.
