# Behavior tests

The connected service is proven by tests that use it as a caller does: HTTP requests to the built program over its real SQLite store, asserting the status, the problem+json body with its `code` and `detail`, and what later requests show. Every rule, every refusal, every ticket state, the 7 day rule, and concurrent requests are covered. No test calls a single function on its own.

Architecture: each test builds the program with `buildApp`, as `src/main.ts` does, over a fresh SQLite file migrated by the program's own migrations, and sends real HTTP to it. The clock is the only stand-in, so the 7 day rule and session expiry are reached by moving it; housekeeping runs through the same start function `src/main.ts` calls. Tests live in `tests/`, one folder per part of the product, a positive and a negative file per behavior area, and run with `npm test`.
