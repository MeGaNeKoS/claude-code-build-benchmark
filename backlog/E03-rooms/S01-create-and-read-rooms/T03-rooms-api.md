---
status: done
depends_on: [E03/S01/T02]
---

# Rooms API

## Done when

- `server/rest` serves `POST /v1/rooms` (admin), `GET /v1/rooms`, `GET /v1/rooms/{id}` (signed in), with opening hours in JSON as one entry per weekday name, `null` for closed.
- The admin check answers 403 `permission_required` for a member on every admin route; tests show it, and show the configured admin passing it (criteria carried from E02/S01 and E02/S02).
- `cmd/server` wires the booking store and service with the configured zone.
- `httptest` tests cover every story criterion except the grid line, which the service tests own.
