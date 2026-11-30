---
status: done
depends_on: [E02/S01/T01, E02/S01/T02]
---

# Accounts API

## Done when

- `server/rest` serves `POST /v1/accounts`, `POST /v1/sessions`, `DELETE /v1/sessions/current` with the codes in the story.
- A bearer token middleware turns `Authorization: Bearer` into an `accounts.Caller` on the request context, or answers 401.
- The admin check (403 for a member) is built and tested with the first admin route, in E03/S01/T03; until then no production code would call it.
- `cmd/server` wires the accounts store and service.
- `httptest` tests on a temporary database cover every story criterion, the lock with `Retry-After` included, and a malformed JSON body (400) and missing fields (422 with field codes).
