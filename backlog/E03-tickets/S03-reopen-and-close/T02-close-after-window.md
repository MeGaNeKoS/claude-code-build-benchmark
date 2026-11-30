---
status: done
owner: implementer-repo
depends_on: [E03/S03/T01]
---

# T02 Close after the window

## Done when

- A job in the service runs every 60 seconds and sets every `resolved` ticket whose `resolved_at` is 7 days or more in the past to `closed`, with `closed_at` equal to `resolved_at` plus 7 days; shown through a scratch entry with a stand-in clock.
- On a `closed` ticket, comment, take, and resolve each answer 409 `ticket_closed` with a `detail` giving the time it closed; reopen answers 409 `reopen_window_ended` with a `detail` giving the time the window ended. The ticket and its comments are unchanged afterwards.
- On a `resolved` ticket past its 7 days that the job has not reached yet, comment, take, and resolve answer the same 409 `ticket_closed`, and reopen answers the same 409 `reopen_window_ended`.
- Closed tickets still appear in lists and can be read, with their comments, by the opener and by agents.
- The job running twice over the same tickets, or stopped midway and started again, leaves each ticket closed once with the same `closed_at`.
- Ctrl+C while the job runs: the process exits within the 20 second shutdown limit.
