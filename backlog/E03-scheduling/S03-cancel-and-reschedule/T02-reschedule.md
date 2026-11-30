---
status: done
owner: roombooking-implementer
depends_on: [E03/S03/T01]
---

# Reschedule

## Done when

- `POST /bookings/{booking_id}/reschedule` with `room_id` and `slot_start` by the owner answers 200 with the booking at its new room and slot, same id and created at.
- The target passes every check of booking a seat, with the same codes; the booking being moved does not count as the owner's booking for that hour, so moving to another room at the same hour works.
- The same room and slot is refused 422 `reschedule_same_slot`.
- The original slot must not have started (422 `slot_started`); a cancelled booking is refused 409 `booking_cancelled`; another person's or an unknown booking answers 404.
- After any refusal the booking is exactly as before; after success the old seat is free.
