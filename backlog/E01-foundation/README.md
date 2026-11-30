# Foundation

A service that builds, lints, starts on a migrated SQLite database, answers health and readiness, logs every request, answers errors as problem+json, and stops cleanly on an interrupt or SIGTERM.

Rests on: the layered layout of `ARCHITECTURE.md`, SQLite through `modernc.org/sqlite` and goose, the standard library for everything else, Go pinned to go1.26.11.
