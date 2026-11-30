---
status: done
owner: repo-implementer
depends_on: [E06/S05/T01]
---

# T02 Promotion tests

## Done when

Tests in `tests/waitlist/` hold each criterion of E03/S03/T02 through cancel and reschedule: the earliest waiter promoted, seen in their `GET /me/bookings` and gone from `GET /me/waitlist`, the entry `promoted`; a reschedule out of a full slot, to another room and to another hour of the same room, promoting in the slot it left; a waiter holding a booking for that hour `skipped` and the next promoted; all skipped leaving the seat free; the cancel response unchanged; a waiter who joined two rooms in one hour and is promoted in one being skipped in the other when its seat frees. Race: capacity 3, three cancels at once with four waiters gives the three earliest one booking each, the fourth still waiting, and 3 confirmed bookings in the slot.
