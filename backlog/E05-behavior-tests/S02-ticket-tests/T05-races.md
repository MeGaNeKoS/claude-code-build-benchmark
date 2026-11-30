---
status: done
owner: service
depends_on: [E05/S02/T04]
---

# T05 Concurrent request tests

## Done when

- Two takes of one open ticket at once: one 200, one 409 `ticket_not_open`; the ticket reads `in_progress` with the agent assigned.
- Two resolves of one in progress ticket at once: one 200, one 409 `ticket_not_in_progress`; the ticket reads `resolved` with one `resolved_at`.
- Two reopens of one resolved ticket at once by the opener: one 200, one 409 `ticket_not_resolved`; the ticket reads `open`.
- A reopen and a take of one resolved ticket at once: the ticket ends in a state the transition table allows from the answers given (reopen 200 and take 200 leaves `in_progress`; reopen 200 and take 409 `ticket_not_open` leaves `open`; reopen refused leaves `resolved`), never any other combination.
- Twenty comments on one ticket at once, by the opener and the agent: all 201 with distinct ids, and the comment list holds exactly those twenty, oldest first.
- Ten reads of one resolved ticket at once, with the clock past its window: all 200 `closed` with the same `closed_at`, and every write after is 409 `ticket_closed`.
- Each race is repeated enough times in one test to reach both orders, and every request in it is started together and waited for under a time limit that fails the test.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
