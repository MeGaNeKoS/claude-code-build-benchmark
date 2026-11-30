# Rooms

As the admin, I can create rooms with a capacity and weekly opening hours. As anyone signed in, I can list rooms and read one.

## Acceptance criteria

- The admin creates a room with name, capacity, and per weekday hours, and gets it back with its id.
- A person creating a room is refused 403.
- Invalid name, capacity, or hours are refused with a code naming which.
- Anyone signed in lists rooms and reads one by id; an unknown id answers 404.
