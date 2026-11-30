---
status: done
owner: repo-implementer
depends_on: [E03/S03/T01]
---

# T02 Promotion when a seat frees

## Done when

- Cancelling a booking in a full slot with waiters gives the seat to the earliest joined waiter: a confirmed booking for them appears in their `GET /me/bookings`, and their entry leaves `GET /me/waitlist` with status `promoted`.
- A reschedule out of a full slot with waiters promotes in the old slot the same way.
- A waiter who holds a confirmed booking for that hour when the seat frees is skipped: their entry ends as `skipped`, and the next in line is promoted. With every waiter skipped, the seat stays free.
- The cancel or reschedule and its promotion commit together: the day view never shows the freed seat empty while a waiter who qualifies remains.
- With concurrent cancels in one slot, each freed seat goes to a different waiter and the slot never exceeds capacity.
