# S01 Rooms

As the admin, I can create rooms with a name, a capacity, and opening hours per weekday. As anyone signed in, I can list rooms and read one.

## Acceptance criteria

- The admin creates a room; a non admin is refused 403.
- A room with a bad name, capacity, or opening hours is refused with the field and the reason.
- Anyone signed in lists rooms not deleted and reads one by id.
