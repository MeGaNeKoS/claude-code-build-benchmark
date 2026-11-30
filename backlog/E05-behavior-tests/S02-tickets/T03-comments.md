---
status: done
owner: service-implementer
depends_on: [E05/S02/T02]
---

# Comment tests

## Done when

- Tests assert every criterion of E03/S02/T01: the owner and the agent comment, each with its `authorRole`; the ticket then shows the comments oldest first and its `updatedAt` at the last one.
- Another customer, a random UUID, and a non UUID id answer `404 not_found`; an empty, whitespace only, too long, or missing body answers `400 request_invalid` with the field's error, and no comment is stored.
