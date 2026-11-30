# E05 Waitlist

A person waits in line for a full slot and gets the booking automatically when a seat frees, without a notification: it appears in their bookings.

Decision: a waitlist entry is one row per person, room, and slot, ordered by when it joined. Promotion runs in the same transaction as the write that frees the seat. An entry for a started slot is ignored, so no background job exists.
