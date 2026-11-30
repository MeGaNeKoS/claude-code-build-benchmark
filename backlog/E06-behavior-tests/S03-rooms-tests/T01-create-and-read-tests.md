---
status: done
owner: repo-implementer
depends_on: [E06/S02/T04]
---

# T01 Create and read room tests

## Done when

Tests in `tests/rooms/` hold each criterion of E03/S01/T01 through `POST /rooms`, `GET /rooms` and `GET /rooms/{id}`: the 201 body and its read back; 403 and 401; each `invalid_field` naming its field (name length 0 and 101, capacity 0 and 501, an unknown or null weekday, hour 25, open equal to close), with 1, 100, 500 and 0 to 24 accepted; `room_name_taken` ignoring case; the list in name order without deleted rooms; a missing weekday reads back closed; an unknown id 404.
