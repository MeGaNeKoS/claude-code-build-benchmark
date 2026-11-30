# S01 Room catalogue

As the admin, I create rooms with a capacity and weekly opening hours. As a signed in person, I list the rooms and look at one.

## Acceptance criteria

- The admin creates a room and every signed in person sees it in the list and by id.
- A member trying to create a room gets 403; an invalid room is refused with 422 naming the field.
