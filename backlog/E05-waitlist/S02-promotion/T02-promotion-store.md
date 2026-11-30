---
status: done
depends_on: [E05/S02/T01]
---

# Promotion store

## Done when

- `repositories/booking` loads what the promotion rule needs and writes its outcome inside the cancel, reschedule, and replace room transactions.
- Tests on a temporary SQLite file cover each freeing path end to end, a forced failure after the promotion write rolling back the whole request, and a concurrent cancel and new booking for the freed seat ending with the slot at most at capacity.
- An `httptest` test shows a member's promoted booking in `GET /v1/me/bookings` after another member cancels.
