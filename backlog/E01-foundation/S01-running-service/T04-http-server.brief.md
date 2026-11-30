# Brief: E01/S01/T04 HTTP server

## Must

1. `GET /healthz` answers 200 with `{"status":"ok"}`.
   Test: `httptest` request to `rest.NewHandler(deps)`; observe status and body.
   Missing: 404 problem from the fallback.
2. `GET /readyz` answers 200 with `{"status":"ready"}` when the readiness check returns nil and draining has not started; 503 problem with code `not_ready` when the check returns an error, and also after `Readiness.StartDraining()` even though the check passes. The check gets a context bounded by a named 2 s timeout.
   Test: rows for check nil, check error, draining with check nil; observe status, content type, and `code`.
   Missing: draining is ignored and the row answers 200.
3. Every error response is written by one function, `WriteProblem`, as RFC 9457 `application/problem+json`: `type` (`urn:roombooking:problem:<code with dashes>`), `title`, `status` equal to the status line, `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, and `errors` always an array, `[]` when empty. A 401 also sets `WWW-Authenticate: Bearer`. An error that is not an `*AppError` after `toAppError` is logged with its cause and answered 500 `internal_error`, with none of the cause in the body.
   Test: call `WriteProblem` on a recorder with an `*AppError` carrying field errors, one with none, one 401, and a plain `errors.New("secret cause")`; observe every field, `errors` as `[]` not `null`, the header on the 401, and that "secret cause" is absent from the body but present in the log.
   Missing: `errors` encodes as `null`, or the cause leaks.
4. An unknown path answers 404 problem `not_found`; a known path with a wrong method answers 405 problem `method_not_allowed` with an `Allow` header listing the allowed methods.
   Test: `GET /nope` and `POST /healthz`; observe status, content type, `code`, and `Allow`.
   Missing: `ServeMux`'s plain text answers.
5. Every response carries `X-Request-Id`, a fresh random value per request from `crypto/rand`; an incoming `X-Request-Id` header is ignored. The same ID appears in a problem body's `request_id` and in the request log line.
   Test: two requests, one sending `X-Request-Id: injected`; observe two different IDs, neither `injected`, and the ID matching body and log.
   Missing: no header, or the incoming value is echoed.
6. Each request writes exactly one JSON log line, at info level, with keys `request_id`, `method`, `route`, `status`, `bytes`, `duration_ms`. `route` is the matched `ServeMux` pattern (for example `GET /healthz`), or `unmatched` when none matched; the raw path is never logged. A method outside GET, HEAD, POST, PUT, PATCH, DELETE, OPTIONS is logged as `OTHER`.
   Test: requests to `/healthz`, `/nope/<1000 random characters>`, and a method `XYZ` to `/healthz`, logging into a buffer through `slog.NewJSONHandler`; observe one line each with the keys, `route` values `GET /healthz` and `unmatched`, the long path absent, `method` `OTHER`.
   Missing: the raw path appears, or there is no line.
7. A panic in a handler before any output is logged at error level with the panic value and stack, answered 500 `internal_error`, and the next request is served normally. A panic after output started is logged the same way and the response is cut off, never completed as a success.
   Test: inside the package, build the middleware chain around a test handler that panics at once, and one that writes headers and part of a body then panics, served by `httptest.NewServer`; observe the 500 problem for the first; for the second, observe the client's read of the body returns an error; then a request to a normal handler on the same server answers 200. The log buffer holds the stack.
   Missing: the second case reads as a clean 200, or the server stops answering.
8. A request body larger than 64 KiB is refused with 413 problem `payload_too_large` before the handler runs when its declared `Content-Length` exceeds the limit; a body without a declared length is wrapped so reading past the limit returns `*http.MaxBytesError`.
   Test: inside the package, a test handler that records whether it ran and reads its body; send 64 KiB + 1 with `Content-Length` (observe 413, handler not run), then the same bytes chunked (observe the handler's read error is a `*http.MaxBytesError`), then exactly 64 KiB (observe a full read).
   Missing: the handler runs and reads the whole body.
9. `rest.NewHTTPServer(addr, handler)` returns an `*http.Server` with read header timeout 5 s, read timeout 15 s, write timeout 60 s, idle timeout 120 s, each a named constant.
   Test: observe the four fields.
   Missing: zero values.
10. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./server/rest/...` pass. Commit as one signed commit on `main`, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` at the root is the approved map; its HTTP server section holds the values used here. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `api\references\problem-json\index.md` and `api\references\problem-json\go.md` for the problem body, and `coding-practices\references\areas\backend\what-breaks.md` (A Server That Accepts Requests).

Change map:
- Responsibility: `server/rest/` (module in `ARCHITECTURE.md`) owns the router, middleware, problem formatter, readiness, and the HTTP server's settings. Files: `server.go` (`NewHTTPServer`, timeouts), `handler.go` (`Dependencies`, `NewHandler`, route registration), `middleware.go` (request ID, request log, recovery, body limit, routing fallback), `problem.go` (`ProblemCode`, `AppError`, `FieldError`, categories, `WriteProblem`, `toAppError`), `health.go` (`Readiness`, the two routes).
- Dependency: rest imports nothing in the project yet. `cmd` will import it in T05.
- Boundary: errors become problem+json here and nowhere else; `toAppError` is the one product error mapping and has no product errors to map yet.
- Seam: `rest.NewHandler` through `httptest`; the panic and body limit cases through the unexported middleware chain from tests inside the package, since no production route panics or reads a body yet.
- Reuse: `net/http` `ServeMux` patterns and its matched pattern on the request, `http.MaxBytesReader` and `*http.MaxBytesError`, `http.ErrAbortHandler` for cutting a started response, `crypto/rand` for IDs, `log/slog`, `runtime/debug.Stack`.

Function plan, in fill order:

```go
type Dependencies struct {
	Logger    *slog.Logger
	Readiness *Readiness
}

func NewHandler(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	registerHealthRoutes(mux, deps.Readiness)
	routed := withProblemFallback(mux)
	return withRequestID(withRequestLog(deps.Logger, withRecovery(deps.Logger, withBodyLimit(routed))))
}

type ReadinessCheck func(ctx context.Context) error

func NewReadiness(check ReadinessCheck) *Readiness
func (r *Readiness) StartDraining()
func (r *Readiness) ready(ctx context.Context) error

func NewHTTPServer(addr string, handler http.Handler) *http.Server
func WriteProblem(w http.ResponseWriter, requestID string, err error)
func toAppError(err error) error
func requestIDFrom(ctx context.Context) string
```

- `registerHealthRoutes(mux *http.ServeMux, readiness *Readiness)`: the two routes of Musts 1 and 2.
- `withProblemFallback(mux *http.ServeMux) http.Handler`: answers Must 4 as problems; every other request goes to the mux.
- `withRequestID(next http.Handler) http.Handler`: Must 5; stores the ID in the request context.
- `withRequestLog(logger *slog.Logger, next http.Handler) http.Handler`: Must 6.
- `withRecovery(logger *slog.Logger, next http.Handler) http.Handler`: Must 7.
- `withBodyLimit(next http.Handler) http.Handler`: Must 8.
- `Readiness` holds the check and a draining flag safe for concurrent use; `ready` returns a draining error, the check's error, or nil.

Middleware that needs to see status, bytes, or whether output started shares one response writer wrapper. Write no comments.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Never run a docker command here." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
