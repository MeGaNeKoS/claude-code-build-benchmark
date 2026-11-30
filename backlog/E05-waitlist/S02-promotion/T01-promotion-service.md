---
status: done
depends_on: [E05/S01/T03]
---

# Promotion service

## Done when

- `services/booking` holds the promotion rule as a function over a slot's free seats and its waiting entries with each person's bookings that hour, returning who is promoted and who is dropped.
- Cancel, reschedule, and replace room apply it to every slot they free seats in, inside their write transaction.
- Table tests cover: one seat and one eligible waiter, one seat with the first waiter skipped, several seats from a capacity raise, every waiter skipped, nobody waiting, and the drop of the promoted person's other entries.
- The service tests of cancel, reschedule, and replace room that held "the seat stays free" are updated to the promotion outcome where people wait, and named in the report.
