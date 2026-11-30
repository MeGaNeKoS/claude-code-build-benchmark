---
status: done
owner: service-implementer
depends_on: [E03/S03/T04]
---

# Test harness and requests the service refuses

## Done when

- `npm test` builds what it needs and runs every file under `tests/`, in the foreground, and exits non zero when a test fails.
- Each test starts the program from a fresh database file, holding no rows another test left, and removes it afterwards; tests pass alone and together, in any order.
- Tests assert, through HTTP: an unknown route answers `404 not_found`; a body that is not JSON, a body with the wrong content type, and a body over 65536 bytes answer `400 request_invalid`, `415 unsupported_media_type`, and `413 payload_too_large`; a missing `Authorization` header answers `401 authorization_required` with `WWW-Authenticate: Bearer`, a malformed one `401 authorization_invalid`, an unknown token `401`. Every error body has the seven members of the problem shape and `content-type: application/problem+json`.
