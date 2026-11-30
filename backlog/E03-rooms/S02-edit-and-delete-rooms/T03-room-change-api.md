---
status: done
depends_on: [E03/S02/T02]
---

# Room change API

## Done when

- `server/rest` serves `PUT /v1/rooms/{id}` and `DELETE /v1/rooms/{id}` (admin), with the stranded slots as a problem extension member.
- `httptest` tests cover every story criterion but the concurrency one, which the store tests own.
