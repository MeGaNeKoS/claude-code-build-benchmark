# Edit and delete rooms

As the admin, I replace a room's name, capacity, and hours, or delete it, and the service refuses a change that would strand a future booking, telling me which slots.

## Acceptance criteria

- `PUT /v1/rooms/{id}` replaces the whole room under the same rules as create; 404 for an unknown or deleted room; 403 for a member.
- A replace is 409 `edit_strands_bookings` when a slot not yet started would hold more confirmed bookings than the new capacity, or would be closed by the new hours while holding a confirmed booking; the body lists those slots, at most 20, plus their count.
- Past slots never block an edit.
- `DELETE /v1/rooms/{id}` soft deletes (204); it is 409 `room_has_future_bookings` while a slot not yet started holds a confirmed booking.
- A deleted room is gone from lists and reads, its name is free for a new room, and its bookings stay in history.
- A check and its write happen in one transaction: a booking made concurrently with an edit either blocks the edit or is refused, never stranded.
