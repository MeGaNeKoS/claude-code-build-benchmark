# Brief: E06/S01/T02 Service surface tests

## Must

1. `tests/harness` (package `harness`, code only tests call) builds the program for one test through `app.Build` exactly as `cmd/roombooking` does, with:
   - a fresh database file under `t.TempDir()`, and an option to reuse a given path (a "restart" on the same database);
   - `ROOMBOOKING_TIMEZONE` Europe/Berlin by default (import `time/tzdata`), admin email and password fixed in the harness;
   - a stand-in clock the test sets and advances (safe for concurrent use), passed as `app.Clock.Now`, starting by default at `2027-01-04T08:00:00+01:00` (a Monday);
   - a stand-in job timer passed as `app.Clock.After` that records each duration asked of it and returns a channel the test fires;
   - the logger writing JSON into a buffer the test reads (safe for concurrent use);
   - the handler served by `httptest.NewServer(program.Server.Handler)`; the server and the program are closed in `t.Cleanup`.
   It also holds request helpers: send a method, path, optional bearer token and JSON body and get status, headers and body back; decode a problem body; sign up and sign in an account and get its token; the admin's token. Later test tasks add their helpers here.
2. Each test below is in `tests/service/`, in files named `<area>_positive_test.go` and `<area>_negative_test.go` by behavior area (health, problems, request log, startup), and passes in `go test ./tests/service/...` and in one `go test -race ./tests/service/...` run before the report.

### Tests

3. Health and readiness.
   Test: `GET /healthz` is 200; `GET /readyz` is 200; after the test closes the program's database (`Program.Close`), `GET /readyz` is 503 with problem code `not_ready`.
   Missing: without the readiness ping the last request is 200.
4. Problem bodies.
   Test: `GET /nowhere` is 404 `route_not_found` and `PATCH /rooms` is 405 `method_not_allowed` with `Allow: GET, HEAD, POST`; each body is `application/problem+json` with `type` `urn:roombooking:problem:<kebab code>`, `title`, `status` equal to the HTTP status, `detail`, `instance` `/problems/<X-Request-Id of that response>`, `code`, `request_id` equal to the header, and `errors` an empty array.
   Missing: without the catch-all route the 405 case answers 404 or has no `Allow`, and without the formatter the body is plain text.
5. Request body refusals, rows of one test.
   Test: `POST /accounts` with 64 KiB plus one byte is 413 `request_too_large`; with `{`, with an unknown field, and with a valid object followed by `{}` each is 400 `invalid_request`.
   Missing: without the body limit the first row is 400 or 201; without strict decoding the unknown field and trailing rows are 201 or `invalid_field`.
6. Authentication on a protected route, rows of one test.
   Test: `GET /me/bookings` with no `Authorization`, with `Basic x`, with `Bearer` and a random 43 character token is 401 `unauthenticated` with `WWW-Authenticate: Bearer`.
   Missing: without the check the request is 200.
7. Request log.
   Test: after `POST /sessions` for an account and `GET /me/bookings?secret=q` with its token, the log buffer holds one `request` line per request with `request_id` equal to that response's `X-Request-Id`, `method`, `route` (the pattern, such as `GET /me/bookings`), `status`, `duration_ms`, `bytes`, `remote_addr`; the buffer contains neither the password, nor the token, nor `secret=q`.
   Missing: without the logging middleware no `request` line exists; logging the URL or body puts the query or password in the buffer.
8. Startup refusals, rows of one test.
   Test: `config.Load` with each of `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD` absent, and with `ROOMBOOKING_TIMEZONE=Mars/Base`, returns a `*config.VariableError` naming that variable; `app.Build` with an admin email `not an email` and with an 11 character admin password returns a `*config.VariableError` naming the admin variable.
   Missing: without validation `Load` and `Build` return no error.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S01-test-seam/T02-service-surface-tests.md`; the epic README `backlog/E06-behavior-tests/README.md` states how all E06 tests are built. The user asked for behavior tests through the HTTP API with the real database and no unit tests of single functions: write only the tests above, change no product code. A test that fails because the product is wrong is a defect: report it with its output, do not change product code.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file is bounded by scope, not by length ... positive cases in one file, negative cases in a sibling file, and never one file per case."

Password hashing (PBKDF2, 600000 iterations) makes each sign up and sign in slow, more so under `-race`; report the duration of the plain and the `-race` run.

## Report

Each Must by number: the test name proving it, the `go test` output of both runs with durations, and for each test what you observed it doing with the behavior absent, reasoned from the code (never by breaking the product). The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
