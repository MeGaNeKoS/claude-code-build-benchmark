# Room booking

A backend for booking seats in shared rooms by the hour. People sign up, book a seat in a one hour slot up to 30 days ahead, see how full a room is on a day, cancel or reschedule, and wait in line for a full slot; the first in line gets a freed seat automatically. One admin manages rooms and exports bookings as CSV. It runs as one instance behind a TLS proxy. The design and every default are in `architecture-draft.md`, which becomes `ARCHITECTURE.md` once approved.
