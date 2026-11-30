---
status: done
owner: service-implementer
depends_on: [E02/S01/T03]
---

# Open a ticket

## Done when

- `POST /tickets {"title","description"}` with a customer's bearer token answers `201` with `{id, title, description, status:"open", ownerId, assigneeId:null, createdAt, updatedAt, resolvedAt:null, comments:[]}`, title and description trimmed.
- No `Authorization` header answers `401 authorization_required`; a malformed, unknown, or expired token answers `401 authorization_invalid`; both carry `WWW-Authenticate: Bearer`. (Expiry shown through a scratch entry with a stand-in clock.)
- The agent's token answers `403 customers_only`.
- An empty or whitespace title, a title over 200 characters, an empty description, a description over 10,000 characters, or a missing field answers `400 request_invalid` with field `errors`.
