---
status: done
owner: repo-implementer
depends_on: [E04/S01/T01]
---

# T02 A deliberate stream abort is logged as a handler panic

Failing case: when the CSV export fails after the response started, `server/rest/export.go` logs the cause and panics with `http.ErrAbortHandler`; `recoverPanic` in `server/rest/middleware.go` then logs a second line, "handler panicked", with a stack trace, as if the handler had crashed (reported by the implementer of E04/S01/T01, seen in `recoverPanic`'s code).

## Done when

- A panic with `http.ErrAbortHandler` passes through `recoverPanic` without a "handler panicked" line and still aborts the connection: an export failing after its first byte logs only its own cause line, and the client sees an incomplete transfer.
- Any other panic is logged and answered as before: a 500 `internal_error` problem when no header was written.
