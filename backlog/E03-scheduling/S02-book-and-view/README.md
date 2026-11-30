# Book and view

As a person, I can book a seat in a room for a one hour slot, see how full a room is on any day, and list my upcoming bookings. A booking that does not make sense is refused with a clear reason.

## Acceptance criteria

- A booking for a valid future slot with a free seat succeeds.
- A slot not on a local hour, outside opening hours, already started, beyond 30 days, full, or at an hour where I already hold a booking in any room is refused with a distinct code.
- Concurrent bookings never put more confirmed bookings in a slot than its capacity, and never give one person two bookings at one hour.
- The day view lists each slot of a local date with seats taken, correct on both DST change days; the admin also sees who booked.
- My bookings lists my confirmed bookings whose slot has not ended.
