# E04 Bookings

People book one seat in a room for a one hour slot up to 30 days ahead, see their bookings and how full a room is on a day, and cancel or reschedule until the slot starts. Every booking that does not make sense is refused with a stable code and a reason.

Decision: a slot is one hour starting on a local hour in the system time zone, identified by its start instant in UTC. Writes that check capacity or per person rules run in one immediate SQLite transaction, so they are serialized.
