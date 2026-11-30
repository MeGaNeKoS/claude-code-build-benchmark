---
status: done
owner: repo-implementer
depends_on: [E01/S02/T01]
---

# T02 Request handling

## Done when

- The server uses the read header, read, write, and idle timeouts in the architecture; a client that sends headers and never finishes is disconnected within the read header timeout, shown by a test.
- A body over 64 KiB, by declared length or while streaming, is refused with 413 problem+json before it is read whole.
- An unknown path answers 404 and a known path with a wrong method answers 405 with an `Allow` header, both problem+json.
- A panic in a handler is logged with its cause and answered 500 problem+json, and the next request is served. This case is tested at the recovery middleware with a handler that panics, since no route can cause it.
- Every request writes one JSON log line with request id, method, path, status, duration, and bytes written; a path longer than 200 bytes is truncated in the line.
- Every problem+json body has `type`, `title`, `status`, `detail`, and `code`, built by one mapper.
