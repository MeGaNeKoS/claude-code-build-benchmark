# Bookings

People book one seat in a one hour slot, see seats taken per slot on a day, see their own bookings, and cancel or reschedule them until the slot starts. A booking that doesn't make sense is refused with a stable code and a clear reason.

Rests on: shared seats, one booking is one seat in one slot of the hour grid; seat limits are enforced inside one SQLite write transaction, and one confirmed booking per person per hour also by a partial unique index.
