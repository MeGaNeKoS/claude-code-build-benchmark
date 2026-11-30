# E06 Behavior tests

Every rule, refusal, state change and race of the service is held by a Go test that drives it the way a caller does: HTTP requests to the handler of a program built by `app.Build`, over a real SQLite file migrated by the program's own migrations, fresh for each test. The only stand-ins are the clock and the job timer, which reach the program through `app.Build`. There are no unit tests of single functions.

Tests live under `tests/<part>/`, one behavior area per pair of files `<area>_positive_test.go` and `<area>_negative_test.go`; code only the tests call lives in `tests/harness`. A test reads the database directly only for a state no request shows, such as a waitlist entry that has left `GET /me/waitlist` as `promoted`, `skipped` or `expired`.

Each test task's criteria are the criteria of the feature ticket it names: every one of them is held by a test that fails when that behavior is gone.

The shutdown path in `cmd/roombooking` (interrupt, SIGTERM, drain) and a handler panic are not reachable from `tests/` and are not covered.
