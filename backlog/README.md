# Room booking

A backend where people book a seat in a room for a one hour slot, see how full a room is on a day, cancel or reschedule, and wait in line for a full slot. An admin manages rooms and exports bookings as CSV. Clients reach it over a JSON HTTP API behind a TLS proxy.

Statuses: `open`, `in_progress`, `blocked`, `done`, `dropped`.
