# S01 Waiting for a seat

As a signed in person, I join the waitlist of a full slot, see my entries, and find the booking in my bookings when a seat frees.

## Acceptance criteria

- Joining is refused for a slot with free seats, for an hour I already hold a booking, and for any invalid slot.
- A freed seat, by cancel, reschedule, or a capacity increase, goes to the first eligible person in line, skipping and dropping anyone already booked that hour.
- A slot never holds more confirmed bookings than its capacity, under concurrent requests too.
