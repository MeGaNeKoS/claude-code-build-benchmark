---
status: done
owner: service
depends_on: [E05/S02/T03]
---

# T04 Seven day window tests

## Done when

- Positive tests: with the clock at `resolved_at` + 7 days minus 1 second, the opener's reopen answers 200 `open`, and a ticket left alone still reads `resolved` for the opener and the agent, in `GET /tickets/{id}` and `GET /tickets`; with the clock at exactly `resolved_at` + 7 days and later, with no request in between, both reads show `closed` with `closed_at` equal to `resolved_at` + 7 days; after a reopen and a second resolve, the window counts from the second `resolved_at`.
- Negative tests: at that instant and later, the opener's reopen and comment and the agent's take, resolve, and comment each answer 409 `ticket_closed`, and the ticket and its comment list read the same before and after.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
