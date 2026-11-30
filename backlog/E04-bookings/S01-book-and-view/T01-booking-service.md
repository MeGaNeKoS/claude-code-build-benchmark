---
status: done
depends_on: [E03/S01/T03]
---

# Booking service

## Done when

- `services/booking` holds the booking state type, the booking rules as functions over values, and `Service` operations for book, day view, and my bookings.
- `services/booking` holds the hour grid in the system zone: whether an instant is on the hour, whether a slot is open, and the open slots of a room on a local date. Grid tests in `Europe/Berlin` cover a normal day, the spring forward day (one fewer hour), the fall back day (the repeated hour as two slots with different instants), and an instant off the hour by a minute (criterion carried from E03/S01).
- Emails for the admin's day view come from `accounts.Service` through a port the booking service declares.
- Table tests with a fake store and fixed clock cover every rule's positive and negative rows, the 30 day and started edges in the story, and the day view for member and admin.

## Notes

The booking transition function is built with its first caller, cancel, in E04/S02/T01.
