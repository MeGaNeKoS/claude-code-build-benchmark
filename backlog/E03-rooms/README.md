# Rooms

The admin creates rooms with a capacity and weekly opening hours, edits them, and deletes them; everyone signed in lists and reads rooms. An edit or delete that would strand future bookings is refused with the reason.

Rests on: rooms live in the `booking` context with bookings and the waitlist, because a room edit must check, and on a capacity raise promote, bookings in the same transaction. Opening hours and the hour grid are in the one system time zone from configuration.
