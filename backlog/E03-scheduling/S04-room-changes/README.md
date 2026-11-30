# S04 Room changes

As the admin, I can edit a room's name, capacity and opening hours, and delete a room, without stranding anyone's future booking.

## Acceptance criteria

- An edit that would strand future bookings is refused with the reason.
- Deleting a room is a soft delete, refused while it has future bookings.
