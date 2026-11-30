---
status: done
depends_on: [E04/S01/T02]
---

# Booking API

## Done when

- `server/rest` serves `POST /v1/bookings`, `GET /v1/rooms/{id}/slots`, `GET /v1/me/bookings`, with times in RFC 3339 in the system zone.
- A bad date or a range over 366 days is 422 naming the parameter.
- `httptest` tests cover every story criterion except the concurrency ones, which the store tests own.
