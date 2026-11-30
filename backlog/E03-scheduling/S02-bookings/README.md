# S02 Bookings

As a person, I can book one seat in a room for a one hour slot, see how many seats are taken in each slot of a room on a day, list my upcoming bookings, and cancel or reschedule my own until the slot starts. As the admin, I also see who booked each slot.

## Acceptance criteria

- A booking takes one seat; a slot holds at most capacity confirmed bookings, also when requests race.
- A booking is refused with its reason when the room is unknown or deleted, the slot is not on the hour, has started, is more than 30 days ahead, is outside opening hours, is full, or the person already holds a booking for that hour in any room.
- The day view gives each open slot of the date in the system time zone with seats taken, correct on DST days, and booker emails only for the admin.
- Only the owner cancels or reschedules, and only before the slot starts. A cancelled booking stays as a record.
- Reschedule may change room and slot, and is atomic: when the new slot is refused, the old booking is unchanged.
