# E01 Foundation

The service runs as one Go binary on a bare server behind a TLS proxy, stores everything in one SQLite file, reports health and readiness, logs each request, and stops cleanly.

Architecture decision: one process, `net/http` from the standard library, SQLite through `modernc.org/sqlite`, migrations through goose, Go 1.26 pinned at go1.26.11.
