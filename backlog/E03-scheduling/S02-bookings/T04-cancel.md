---
status: done
owner: repo-implementer
depends_on: [E03/S02/T03]
---

# T04 Cancel a booking

## Done when

- `POST /bookings/{id}/cancel` by the owner before the slot starts answers 200 with status `cancelled` and `cancelled_at` set.
- The seat is free again: the day view count drops by one and another person can book it.
- The booking row remains, and it leaves `GET /me/bookings`.
- Another person's booking, or an unknown id, answers 404 `booking_not_found`; the admin cancelling someone else's booking gets the same.
- Cancelling an already cancelled booking answers 409 `booking_cancelled`; cancelling at or after slot start, shown with a stand in clock, answers 422 `slot_started`.
