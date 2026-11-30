# Cancel and reschedule

As a person, I can cancel my booking or move it to another slot or room before the slot starts. A move that is refused leaves my booking as it was.

## Acceptance criteria

- The owner cancels a booking before its slot starts; it stays on record as cancelled with its cancel time.
- The owner moves a booking to a valid slot in any room; it keeps its id.
- A move into a full slot, or one breaking any booking rule, is refused and the booking is unchanged.
- Nobody but the owner can cancel or move a booking, and nobody can once the slot has started.
