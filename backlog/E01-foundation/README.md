# Foundation

A service that builds with the pinned toolchain, passes lint, starts against a SQLite file, answers health checks, logs requests, refuses bad requests in one error format, and stops cleanly.

Rests on: one Go module pinned to go1.26.11, one SQLite file opened with one connection, `net/http` with the standard `ServeMux`, and one problem+json mapper in `server/rest`.
