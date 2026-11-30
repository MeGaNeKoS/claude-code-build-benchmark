---
status: done
owner: repo-implementer
depends_on: [E03/S03/T02]
---

# T01 Edit a room

## Done when

- `PUT /rooms/{id}` by the admin with the full room body answers 200 with the room as stored; a non admin gets 403.
- The same field checks as create apply, and `room_name_taken` ignores the room itself.
- A capacity below the confirmed bookings of any future slot is refused 409 `room_edit_strands_bookings`, with the first such slot in the detail.
- Opening hours that close any future slot holding a confirmed booking are refused 409 `room_edit_strands_bookings`, with the first such slot in the detail.
- A capacity increase promotes waiters into the new seats of each future slot, in line order with the skip rule, in the same commit as the edit.
- A refused edit changes nothing; an unknown or deleted room answers 404 `room_not_found`.
