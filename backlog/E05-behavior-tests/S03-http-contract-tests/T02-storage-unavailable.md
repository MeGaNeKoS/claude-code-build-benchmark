---
status: done
owner: service
depends_on: [E05/S03/T01]
---

# T02 Storage unavailable tests

## Done when

- With another connection holding a write lock on the database file, a ticket write and a sign up each answer 503 `storage_unavailable` as problem+json, after the 5 second busy timeout and before a test limit; after the lock is released, the same requests succeed and the server kept serving throughout.
- No refused request left a row: the ticket list and the email's sign up read as if it was never sent.
- The whole suite passes in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
