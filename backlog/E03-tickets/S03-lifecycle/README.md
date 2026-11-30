# Ticket lifecycle

As an agent, I can take an open ticket and resolve it; as the customer who opened it, I can reopen it for 7 days after it is resolved; after that it is closed and nothing on it changes. Every change that does not fit is refused with a reason.

## Acceptance criteria

- A ticket walks `open` -> `in_progress` (take) -> `resolved` (resolve) -> `open` (reopen) -> `in_progress` -> `resolved`, and each step shows in `GET /tickets/:id`.
- Every refusal listed in this story's tasks answers problem+json with its status, its own `code`, and a `detail` naming the reason in plain words.
- A ticket resolved 7 days ago or more refuses reopen and comments as closed, and shows `closed` on reads within 60 seconds of its 7 day mark.
- Two take requests on one open ticket at once: exactly one gets `200`, the other `409 ticket_not_open`.
