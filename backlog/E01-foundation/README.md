# E01 Foundation

The service builds with a pinned toolchain, lints, starts from its configuration, keeps its data in one SQLite file it migrates itself, answers health and readiness checks, logs every request, refuses bad requests with problem+json, and stops cleanly.

Decision: one Go 1.26.11 process, `net/http`, SQLite through `modernc.org/sqlite`, goose migrations embedded and run at startup, `app.Build` as the single composition root shared by `main` and the tests.
