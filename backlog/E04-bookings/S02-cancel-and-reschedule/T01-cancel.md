---
status: done
depends_on: [E04/S01/T03]
---

# T01 Cancel

## Done when

- `POST /v1/bookings/{bookingID}/cancel` by the owner answers 200 with status `cancelled` and `cancelled_at` set to the clock's now; the seat shows as free in the day view and can be booked again.
- Refused: a booking of another person, the admin included, or a missing one, 404 `booking_not_found`, with identical bodies; a slot at or before now, 409 `slot_started`; an already cancelled booking, 409 `booking_cancelled`.
- The booking state rule is a table test beside its code, every state and transition listed.
