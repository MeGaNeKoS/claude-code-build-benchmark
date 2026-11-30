---
status: done
owner: service-implementer
depends_on: [E03/S03/T03]
---

# Close after seven days

## Done when

- A `resolved` ticket whose 7 day mark has passed shows `status:"closed"` in `GET /tickets/:id` and in lists within 60 seconds of the mark, with no request touching it.
- Housekeeping running again over already closed tickets changes nothing.
- On a `closed` ticket, reopen, take, resolve, and comment each answer `409 ticket_closed`, `detail` saying the ticket is closed and nothing on it changes; reads still answer `200`.
- A comment, take, or resolve on a `resolved` ticket at or past its 7 day mark, before housekeeping has run, answers `409 ticket_closed` and the ticket is `closed` afterwards.
- Expired sessions are gone from the sessions table after the next housekeeping run.
- The shutdown sequence stops housekeeping, and the process still exits 0 within 10 seconds.
- All of the above shown through a scratch entry with a stand-in clock.
