# Brief: E01/S02/T02 Request handling

Read `ARCHITECTURE.md` first. Load the `coding-practices` skill and work from its coder card, and load the `api` skill's Go problem JSON page (`references/problem-json/go.md`) for the error shape. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written.

## Must

1. Every error response is RFC 9457 problem+json written by one function, `writeProblem`, with `Content-Type: application/problem+json` and a body holding `type` (`urn:roombooking:problem:<code with underscores as hyphens>`), `title`, `status` (equal to the status line), `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, and `errors` (always an array, `[]` when empty). A 401 also carries `WWW-Authenticate: Bearer`. An error that is not a typed problem is logged with its cause and answered 500 `internal_error` with no cause in the body. This changes the `/readyz` 503 body built in T01: it gains `instance`, `request_id`, `errors`, and its `type` becomes `urn:roombooking:problem:not-ready`; the T01 readiness test keeps passing and gains assertions on the new fields.
   Test: covered by Musts 3, 4, 5, and the readiness negative test, each asserting the full body shape.
2. Every response carries an `X-Request-ID` header: 16 random bytes, hex encoded, read from the `Random` dependency, generated per request. The same id is in the problem body and in the request's log line.
   Test: `tests/server/requests_positive_test.go`, two requests to `/healthz`, observing two different 32 character hex ids. Missing: no header.
3. An unknown path answers 404 `not_found`; a known path with a wrong method (`POST /healthz`) answers 405 `method_not_allowed` with an `Allow` header listing `GET` (and `HEAD` if the mux allows it).
   Test: `tests/server/requests_negative_test.go`, one table, a row per case, observing status, `Allow`, content type, and body shape. Missing: the mux's plain text answers.
4. A request whose declared `Content-Length` exceeds 65536 bytes answers 413 `payload_too_large` without the handler running; a body that streams past 65536 bytes with no declared length makes the read fail and answers 413 `payload_too_large`.
   Test: the declared length case in `tests/server/requests_negative_test.go`, a `POST /healthz` with a declared length of 65537 and a body the test never finishes sending, observing 413 arrive while the body is still open. The streaming case in `server/rest/limits_test.go` beside the code, since no route reads a body yet: the body limit middleware around a handler that reads its whole body and passes the read error to the mapper, sent 65537 bytes chunked, observing 413 and the problem body; and 65536 bytes chunked, observing the handler's 200. Missing: without the limit both reach the handler and answer 200.
5. A panic in a handler is logged at `error` with the panic value and request id and answered 500 `internal_error`, and the same server answers the next request. When the handler has already written its status, the response is cut (the connection aborted) rather than finished.
   Test: `server/rest/recovery_test.go` beside the code, since no route panics: the middleware stack around a handler that panics before writing, observing 500, the body, the log line (through a `slog` handler writing to a buffer), and a second request answered 200; and around a handler that writes 200 and some bytes and then panics, observing the client's read fail. Missing: without recovery the first case's connection drops with no 500.
6. Every request writes exactly one JSON log line at `info` with `msg` `request`, and attributes `request_id`, `method`, `path`, `status`, `duration_ms`, and `bytes`. A path longer than 200 bytes appears truncated to its first 200 bytes.
   Test: `tests/server/requests_positive_test.go`, a program built with its logger writing to a buffer, a `GET /healthz` and a `GET` of a path of 300 bytes, observing one line each with every attribute, the status 200 and 404, and the second path at 200 bytes. Missing: no line.
7. `rest.NewServer` returns the `http.Server` `main` serves with: read header timeout 5 s, read timeout 15 s, write timeout 60 s, idle timeout 120 s, each a named constant in `server/rest/server.go`. A client that opens a connection and sends part of a request line and no more is disconnected within the read header timeout.
   Test: `tests/server/requests_negative_test.go`, a server from `rest.NewServer` around the built handler on a local listener, a raw TCP client writing `GET /healthz HTTP/1.1\r\n` and nothing else, observing the server close the connection after 5 s and before 7 s (the test's own limit). Missing: with no timeout the read blocks past the test's limit and the test fails.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: all of it is `server/rest`, plus one line in `main.go` (serve with `rest.NewServer`) and `app` passing `Random` through.
- `server/rest/problems.go`: problem codes, the typed problem error, `writeProblem`, `toProblem` (the one mapping from errors to problems; product errors are added to it by later tasks).
- `server/rest/middleware.go`: request id, request log, recovery, body limit, and the order they wrap the mux.
- `server/rest/server.go`: `NewServer` and the timeout constants.
- `server/rest/router.go`: the mux, wrapped so an unmatched path or method becomes a problem.

Dependency: no new edge. `app -> rest` passes `deps.Random`. `rest` imports no store and no `database/sql`.

Boundary: a framework error (no route, wrong method, oversized body) becomes a problem in `rest`. A panic becomes a problem in `rest`.

Seam: the routes through `testapp.New` for Musts 2, 3, 6 and the declared length case of 4; `rest.NewServer` on a local listener for 7; the middleware directly for the streaming case of 4 and for 5, because no route can cause them yet.

Reuse: `rest.NewHandler`, `rest.Dependencies`, `writeProblem` and `problem` from T01 (rework `problem` into the shape below); `testapp.New`. Library facilities: `http.MaxBytesReader` and `*http.MaxBytesError` for the limit; `http.ErrAbortHandler` to cut a started response; `encoding/hex` for the id; `ServeMux.Handler` to learn whether a request matches a pattern (find how the 1.22+ mux reports a method mismatch, and use its `Allow` value rather than computing your own).

### Function plan

`server/rest/problems.go`
- `type problemCode struct { code, title string; status int }`; one package level value per category: `requestInvalid` 400, `invalidCredentials` 401 (later), `notFound` 404, `methodNotAllowed` 405, `payloadTooLarge` 413, `notReady` 503, `internalError` 500. The `type` URI is derived from `code` in one function.
- `type fieldError struct { Field, Code, Detail string }` with JSON names `field`, `code`, `detail`.
- `type problemError struct { code problemCode; detail string; fields []fieldError }` implementing `error`.
- `func newProblem(code problemCode, detail string, fields ...fieldError) *problemError`.
- `func toProblem(err error) *problemError`: `errors.As` a `*problemError` and return it; `errors.As` a `*http.MaxBytesError` and return `payloadTooLarge`; otherwise nil.
- `func writeProblem(w http.ResponseWriter, r *http.Request, logger *slog.Logger, err error)`: `toProblem(err)`; when nil, log `unhandled error` with request id and cause at `error` and use `internalError`; set `WWW-Authenticate` on 401, the content type, the status, and encode the body; an encode failure is logged.
- `func requestIDFrom(ctx context.Context) string`.

`server/rest/middleware.go`
- `func withRequestID(random io.Reader, next http.Handler) http.Handler`: reads 16 bytes; on a read failure logs it and answers 500 through `writeProblem`; stores the id in the context and the response header.
- `func withRequestLog(logger *slog.Logger, now func() time.Time, next http.Handler) http.Handler`: wraps the writer to record status and bytes; logs after `next` returns, on every exit, the panic path included (the recovery sits inside it).
- `func withRecovery(logger *slog.Logger, next http.Handler) http.Handler`: recovers; when nothing was written, logs and calls `writeProblem` with an internal error; when the status was written, logs and re panics `http.ErrAbortHandler`.
- `func withBodyLimit(logger *slog.Logger, next http.Handler) http.Handler`: refuses a declared length over `maxBodyBytes` with `payloadTooLarge` before `next`; otherwise wraps the body in `http.MaxBytesReader`.
- `func truncateForLog(text string) string` with `maxLoggedTextBytes = 200`, cutting on a UTF 8 boundary at or below 200 bytes.
- Order, outermost first: request id, request log, recovery, body limit, router.

`server/rest/router.go`
- `NewHandler` builds the mux and returns the middleware stack around `routeOrProblem(mux)`.
- `func routeOrProblem(mux *http.ServeMux, logger *slog.Logger) http.Handler`: when the mux has no pattern for the request, answers `notFound` or `methodNotAllowed` (with `Allow`) through `writeProblem`; otherwise serves.
- `Dependencies` gains `Random io.Reader` and `Now func() time.Time`.

`server/rest/server.go`
- `func NewServer(handler http.Handler, logger *slog.Logger) *http.Server`: the four timeouts as named constants, `ErrorLog` bridged to `logger`.

`main.go`: serve with `rest.NewServer(a.Handler(), logger)`.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A file over 1000 lines is full, tests included." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name that covers it and its result. List the files created or changed. Give the final output of the commands in Must 8.
