# Promotion

As a person waiting for a full slot, I get the booking automatically when a seat frees, unless I already hold a booking for that hour.

## Acceptance criteria

- A cancel in a full slot with people waiting gives the oldest waiting entry's person a confirmed booking for that slot in the same request, and the entry becomes `promoted`.
- A reschedule away from a full slot promotes the same way.
- Raising a room's capacity promotes as many waiting entries per future slot as there are new free seats, in join order.
- A waiter who holds a confirmed booking for that hour in any room is skipped, their entry becomes `dropped`, and the next in line is promoted.
- A promoted person's other waiting entries for that hour become `dropped`.
- With nobody eligible waiting, the seat just stays free.
- If anything in the freeing request fails, nothing of it remains: the seat, the promotion, and the drops all roll back together.
