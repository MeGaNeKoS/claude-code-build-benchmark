# E03 Rooms, bookings and waitlist

Admins run rooms with a capacity and weekly opening hours. People book one seat in a one hour slot, see how full a room is on a day, cancel or reschedule their own bookings, and wait in line for a full slot, getting the seat automatically when one frees. A booking that does not make sense is refused with a clear reason.

Architecture decision: one `scheduling` context owns rooms, the slot grid, bookings and the waitlist. Slots are one hour on the hour in one system time zone. Every write that checks seats runs in a SQLite transaction that takes the write lock when it begins.
