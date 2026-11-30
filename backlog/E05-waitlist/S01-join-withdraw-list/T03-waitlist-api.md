---
status: done
depends_on: [E05/S01/T02]
---

# Waitlist API

## Done when

- `server/rest` serves `POST /v1/waitlist-entries`, `POST /v1/waitlist-entries/{id}/withdraw`, `GET /v1/me/waitlist-entries`.
- `httptest` tests cover every story criterion.
