# Waitlist

As a person, I can wait in line for a full slot, and when a seat frees, the first in line gets the booking automatically. I see my entries without a position.

## Acceptance criteria

- Joining is allowed only for a full slot, at an hour where I hold no booking, once per room and slot.
- A cancel or a reschedule away promotes the earliest waiter in the same transaction; a waiter holding a booking for that hour is skipped and dropped, and the next one is promoted.
- An entry for a started slot is never promoted and not listed.
- A promoted person sees the booking in their bookings.
