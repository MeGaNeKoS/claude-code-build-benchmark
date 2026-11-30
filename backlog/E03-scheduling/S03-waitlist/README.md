# S03 Waitlist

As a person, I can wait in line for a full slot and get the seat automatically when one frees, and see my own waiting entries. An entry ends when its slot starts.

## Acceptance criteria

- Joining is refused for a slot with free seats, and for an hour where the person already holds a booking.
- When a seat frees by cancel or reschedule, the first in line gets the booking. A waiter who already holds a booking for that hour is skipped, their entry dropped, and the next in line promoted.
- People see their own waiting entries without a position; a promotion shows as a booking in their bookings. No notification is sent.
- A waiting entry ends when the slot starts.
