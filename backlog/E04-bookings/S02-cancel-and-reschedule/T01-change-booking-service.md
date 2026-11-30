---
status: done
depends_on: [E04/S01/T03]
---

# Change booking service

## Done when

- `services/booking` offers cancel and reschedule; both go through the booking transition function, which this task builds (`confirmed` to `cancelled` only, `cancelled` final), and reschedule reuses the booking rules of book.
- Table tests with a fake store and fixed clock cover each criterion of the story but the concurrency one.
