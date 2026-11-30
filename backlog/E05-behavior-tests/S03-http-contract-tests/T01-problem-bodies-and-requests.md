---
status: done
owner: service
depends_on: [E05/S02/T05]
---

# T01 Problem body and request handling tests

## Done when

- Every error answer seen across one row each of 400, 401, 403, 404, 405, 409, 413, and 429 has `Content-Type` `application/problem+json` and a body with `type` `urn:ticketdesk:problem:` followed by its code, `title`, `status` equal to the HTTP status, `detail`, `instance`, `code`, `request_id` equal to the `X-Request-ID` response header, and `errors` as an array.
- An `X-Request-ID` of 1 to 64 letters, digits, and `-` is echoed in the response header and the problem body; one of 65 characters, one with another character, and none at all get a new UUID4 instead.
- A body over 64 KiB is 413 `payload_too_large` both when declared by `Content-Length` and when sent chunked with no length, and no ticket is created; a body of exactly 64 KiB is not refused for size.
- An unknown route is 404 `not_found`; a wrong method on a route that exists is 405 `method_not_allowed`; a body that is not JSON, and a JSON array in place of an object, are 400 `request_invalid`.
- The tests pass in one foreground run of the epic's command, or a failure is filed as a defect task with its output.
