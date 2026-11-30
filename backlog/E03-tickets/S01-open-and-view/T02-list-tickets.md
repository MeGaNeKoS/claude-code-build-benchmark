---
status: done
owner: service-implementer
depends_on: [E03/S01/T01]
---

# List tickets

## Done when

- `GET /tickets` with a customer's token answers `200 {items, nextCursor}` holding only that customer's tickets, newest first, without comments.
- With the agent's token it holds every customer's tickets, newest first.
- `?limit=2` returns 2 items and a `nextCursor`; passing it returns the next 2 with no repeat and no gap; the last page has `nextCursor: null`. Default limit is 20.
- `limit` of 0, over 100, or not a number, or a `cursor` that does not decode, answers `400 request_invalid` with field `errors`.
- Without a valid token: `401`.
