# Scheduling

Rooms with seats and weekly opening hours, a one hour slot grid in one system time zone, bookings of one seat per slot, a day view, cancel and reschedule, and a waitlist that fills freed seats automatically.

Rests on: one `scheduling` context owns rooms, slots, bookings, and waitlist entries; every write runs in one SQLite transaction on the single connection, so seat counts and promotion cannot race; one person per slot start is a unique index.
