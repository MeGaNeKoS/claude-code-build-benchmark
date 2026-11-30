---
status: done
depends_on: [E05/S03/T02]
---

# Export service

## Done when

- `services/booking` offers export rows for a range and optional room as a sequence the caller consumes row by row, with emails fetched from accounts per page, not per row.
- The range rule (both dates, order, 366 days) is a function of this package with table tests.
- Service tests with a fake store cover the range rule, the room filter, the order, and the email lookup per page.
