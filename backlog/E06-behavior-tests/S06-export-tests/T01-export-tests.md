---
status: done
owner: repo-implementer
depends_on: [E06/S05/T03]
---

# T01 Export tests

## Done when

Tests in `tests/export/` hold each criterion of E04/S01/T01 through `GET /admin/exports/bookings.csv`, reading the body with a CSV parser: headers and filename; the header row; confirmed and cancelled bookings with their values, waitlist entries absent; the inclusive local date range, a booking just before and just after it excluded; the room filter including a deleted room; row order; each formula prefix neutralized and commas, quotes and newlines round tripping; each refusal in the feature brief's order; 366 days accepted and 367 refused; both 02:00 bookings of the fall back day exported.
