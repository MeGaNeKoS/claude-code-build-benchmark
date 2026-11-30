---
status: done
depends_on: [E04/S02/T01]
---

# T02 Reschedule

## Done when

- `POST /v1/bookings/{bookingID}/reschedule` with a room id and start answers 200 with the same booking id and `created_at`, and the new room and slot; the old slot's seat is free and the new slot's is taken in the day view.
- Moving to another room in the same hour is accepted.
- Every refusal of T01 Book a seat applies to the target slot with the same code, and after each the booking is unchanged, shown by reading it back.
- Refused: the slot and room it already holds, 422 `same_slot`; a booking whose current slot has started, 409 `slot_started`; a cancelled booking, 409 `booking_cancelled`; another person's or a missing booking, 404 `booking_not_found`.
- Two concurrent reschedules into the last free seat of a slot give one success.
