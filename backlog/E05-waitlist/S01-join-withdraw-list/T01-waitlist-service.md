---
status: done
depends_on: [E04/S02/T03, E03/S02/T03]
---

# Waitlist service

## Done when

- `services/booking` holds the waiting entry state type and its transition function, the join rules as functions over values, and `Service` operations for join, withdraw, and my entries.
- Book and delete room end the entries the story names as `dropped`, through the transition function; reschedule drops the person's other waiting entries for the new hour as book does, per `ARCHITECTURE.md` (Waitlist: "Whenever a person gains a confirmed booking for an hour (booking, rescheduling, or promotion)").
- Table tests with a fake store and fixed clock cover each join rule's positive and negative rows, withdraw from each state, and the two drop rules.
