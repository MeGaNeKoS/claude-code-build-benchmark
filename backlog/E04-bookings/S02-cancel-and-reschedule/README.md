# S02 Cancel and reschedule

As the person who booked, I cancel a booking or move it to another slot or room, until the slot starts. A move that is refused leaves my booking as it was.

## Acceptance criteria

- The owner cancels and reschedules; anyone else, the admin included, gets 404.
- A reschedule that breaks any booking rule changes nothing.
- Neither works once the slot has started.
