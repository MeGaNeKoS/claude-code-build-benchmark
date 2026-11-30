---
status: done
owner: repo-implementer
depends_on: [E03/S02/T04]
---

# T05 Reschedule a booking

## Done when

- `POST /bookings/{id}/reschedule` with `{"room_id","slot_start"}` by the owner answers 200 with the same booking id at the new room and slot.
- The old slot's seat is free and the new slot's seat is taken, shown in both day views.
- The new slot is checked with every refusal of booking (E03/S02/T01), each answering its code; on any refusal the booking is unchanged.
- Moving to another room in the same hour is allowed; moving to the booking's current room and slot answers 422 `same_slot`.
- The owner check and the started and cancelled refusals are the same as cancel (E03/S02/T04).
