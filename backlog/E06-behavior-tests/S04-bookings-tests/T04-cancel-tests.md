---
status: done
owner: repo-implementer
depends_on: [E06/S04/T03]
---

# T04 Cancel tests

## Done when

Tests in `tests/bookings/` hold each criterion of E03/S02/T04 through `POST /bookings/{id}/cancel`, with the stand-in clock: the 200 body with `cancelled_at` at the clock's time; the seat free in the day view and bookable by another account in a full slot; the owner able to book that hour again; the row kept as `cancelled`; `booking_not_found` for another account, the admin, unknown and malformed ids; `booking_cancelled` on a second cancel; `slot_started` at the slot start and after it, with the booking still confirmed. Two concurrent cancels of the same booking give one 200 and one 409.
