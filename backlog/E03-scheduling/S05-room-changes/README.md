# Room changes

As the admin, I can edit a room's name, capacity, and hours, and delete a room, without stranding anyone's future booking.

## Acceptance criteria

- An edit that keeps every future confirmed booking inside the new hours and capacity succeeds; one that does not is refused, naming the affected slots.
- A capacity raise promotes waiters into the new seats.
- Deleting a room with no future confirmed bookings hides it from listing and booking, and its bookings stay on record; with future bookings it is refused.
