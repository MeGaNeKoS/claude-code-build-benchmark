# Service foundation

The service exists as a signed git repository and runs: it starts from config, prepares its database, answers HTTP with problem+json errors, and stops cleanly.

Architecture: one Node process, Fastify over one SQLite file through better-sqlite3, wired once in `buildApp`, as `ARCHITECTURE.md` lays out.
