---
status: done
owner: roombooking-implementer
depends_on: [E03/S02/T03]
---

# Cancel

## Done when

- `POST /bookings/{booking_id}/cancel` by the owner, before the slot starts, answers 200 with the booking as `cancelled` with `cancelled_at`.
- The seat is free afterwards: the day view counts one fewer and another person can book it.
- Another person's booking, and an unknown id, answer 404 `booking_not_found`.
- An already cancelled booking is refused 409 `booking_cancelled`; a started slot 422 `slot_started`, the same code and status as booking a started slot, since one code has one status.
