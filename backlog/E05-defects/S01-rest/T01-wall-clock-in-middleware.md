---
status: done
owner: repo-implementer
depends_on: [E01/S01/T02]
---

# T01 Middleware reads the wall clock directly

Failing case: `logRequest` and `recoverPanic` in `server/rest` call `time.Now` themselves, against the rule that a clock arrives as a parameter (reported by the implementer of E01/S01/T02).

## Done when

- The clock reaches `server/rest` through `rest.Dependencies`, wired once in `app`, and no function in `server/rest` calls `time.Now` or `time.Since` on its own.
- Request log lines still carry `duration_ms`, shown by a request and its log line.
