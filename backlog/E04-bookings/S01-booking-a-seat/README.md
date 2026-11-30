# S01 Booking a seat

As a signed in person, I book a seat in an open slot, see my upcoming bookings, and see how many seats each slot of a room's day has taken. As the admin, I also see who booked.

## Acceptance criteria

- A valid booking succeeds, and each booking refusal listed in E04/S01/T01 answers its code.
- Concurrent requests never put more bookings in a slot than its capacity, nor two bookings for one person in one hour.
- The day view is correct on ordinary, closed, and both DST change days.
