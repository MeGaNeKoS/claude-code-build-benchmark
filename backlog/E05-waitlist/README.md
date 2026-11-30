# Waitlist

A full slot has a waitlist. People join it, see their own entries, and withdraw; when a seat frees, the first person in line who can take it gets the booking automatically; entries end when the slot starts.

Rests on: waiting entries live in the `booking` context and promotion runs in the same SQLite write transaction as whatever freed the seat, so a freed seat is never left empty while someone eligible waits. No notifications: people see promotions in their bookings.
