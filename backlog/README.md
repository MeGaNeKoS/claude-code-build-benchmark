# Room booking

A backend where people sign up, book one seat in a room for a one hour slot up to 30 days ahead, see how full a room is on a day, cancel or reschedule their bookings, and wait in line for a full slot that books them automatically when a seat frees. One admin manages the rooms and their opening hours and exports bookings as CSV. Every request that breaks a rule is refused with a stable code and a clear reason. The architecture is `ARCHITECTURE.draft.md` here until it is approved and written to `ARCHITECTURE.md` at the project root.
