# S03 Reopen and close

As a customer, I reopen my resolved ticket if the problem comes back within 7 days; after that the ticket is closed and nothing on it changes, so the record stays final.

## Acceptance criteria

- The opener reopens a resolved ticket before `resolved_at` + 7 days and it is `open` again with no assignee.
- At and after `resolved_at` + 7 days, every read shows the ticket `closed` with `closed_at` = `resolved_at` + 7 days, and every change, comments included, is refused with 409 `ticket_closed`.
- Each is shown with a stand in clock through a scratch entry, since no plain run reaches a time 7 days ahead.
