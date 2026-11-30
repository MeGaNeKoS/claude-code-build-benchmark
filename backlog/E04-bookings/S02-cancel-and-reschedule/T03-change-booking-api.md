---
status: done
depends_on: [E04/S02/T02]
---

# Change booking API

## Done when

- `server/rest` serves `POST /v1/bookings/{id}/cancel` and `POST /v1/bookings/{id}/reschedule`, returning the booking.
- `httptest` tests cover every story criterion but the concurrency one.
