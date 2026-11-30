---
status: done
owner: service
depends_on: [E05/S02/T01]
---

# T02 Comment tests

## Done when

- Positive tests: the opener and the agent each comment on an `open`, an `in_progress`, and a `resolved` ticket, answered 201 with the author, trimmed body, and `created_at` from the clock; a body of 5000 characters after trimming is accepted; `GET /tickets/{id}/comments` lists them oldest first and pages with `limit` and `cursor` with no repeat and no gap; a comment leaves the ticket's status and fields unchanged.
- Negative tests: an empty or whitespace only body, a body of 5001 characters, a missing and a non string body are 400 `request_invalid` naming `body.body`; another customer's comment and comment list, and a missing ticket, are 404 `not_found`; none of the refusals adds a comment.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
