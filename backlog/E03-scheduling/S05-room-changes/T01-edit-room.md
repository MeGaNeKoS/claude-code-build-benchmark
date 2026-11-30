---
status: done
owner: roombooking-implementer
depends_on: [E03/S04/T02]
---

# Edit a room

## Done when

- `PUT /rooms/{room_id}` by the admin with name, capacity, and hours answers 200 with the room as replaced, with the validation codes of creating a room.
- It is refused 409 `room_change_strands_bookings`, listing each affected slot start, when a confirmed booking in a slot not started would fall outside the new hours, or a slot not started would hold more confirmed bookings than the new capacity. The room is then unchanged.
- A capacity raise promotes waiters into each slot not started that now has free seats, by the rules of promotion, in the same transaction.
- A person's request answers 403; an unknown or deleted room 404.
