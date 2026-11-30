# Brief: E01/S01/T02 Service starts, reports health, stops cleanly

## Must

1. Done in the first pass; keep it. In `ARCHITECTURE.md`, the paragraph starting `**Errors.**` reads exactly as below, and nothing else in the file changes. `ARCHITECTURE.md` is excluded from git; do not commit it.

   > **Errors.** Every refusal is `application/problem+json` with `type`, `title`, `status`, `detail`, `instance`, `code`, `request_id`, and `errors`. `type` is `urn:roombooking:problem:<code in kebab case>`, `instance` is `/problems/<request id>`, and `errors` is always an array of `{field, code, detail}`, which is how `invalid_field` names its field. A 401 also sends `WWW-Authenticate: Bearer`. Malformed input is 400, a missing or invalid token 401, a non admin on an admin route 403, an unknown or not owned record 404, a refusal because of current state 409, a rule about the requested time or value 422, a locked sign in 429. Codes: `invalid_request`, `invalid_field`, `unauthenticated`, `forbidden`, `room_not_found`, `booking_not_found`, `email_taken`, `invalid_credentials`, `sign_in_locked`, `room_name_taken`, `slot_not_on_grid`, `slot_started`, `slot_beyond_horizon`, `outside_opening_hours`, `slot_full`, `already_booked_that_hour`, `seats_available`, `already_waiting`, `booking_cancelled`, `same_slot`, `room_edit_strands_bookings`, `room_has_future_bookings`, `export_range_too_long`, `route_not_found` (404), `method_not_allowed` (405), `request_too_large` (413), `internal_error` (500), `not_ready` (503).

2. With `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD` set, `go run ./cmd/roombooking` listens on `ROOMBOOKING_ADDR` (default `127.0.0.1:8080`) and creates the database file. This task does not create the `migrations` package and does not run goose: `go:embed` refuses a pattern with no files (shown in the first pass), and when migrations land is being settled with the user. `infrastructure/sqlite` imports nothing from the project in this task.
3. Each required variable unset or empty, `ROOMBOOKING_TIMEZONE` set to an unknown zone or to `Local`, and `ROOMBOOKING_ADDR` not a valid `host:port`, each make the process exit 1 with one JSON log line naming the variable. When several are wrong, all are named. `UTC` is accepted. The admin password value never appears in any log.
4. The database is opened with WAL journal mode, `busy_timeout` 5000, foreign keys on, synchronous NORMAL, on every connection of the pool, and every transaction begun through `database/sql` takes SQLite's write lock when it begins (`BEGIN IMMEDIATE`). The connection string is built with `net/url`, never joined by hand; a database path holding a space, `?`, or `#` opens that exact file.
5. `GET /healthz` answers 200 with `{"status":"ok"}`. `GET /readyz` answers 200 with `{"status":"ready"}` when a ping of the database succeeds within 2 s, and 503 `not_ready` as problem+json when it fails or times out, logging the cause.
6. An unknown path answers 404 `route_not_found`, and a known path with a method it does not serve answers 405 `method_not_allowed` with an `Allow` header, both as problem+json.
7. Every problem response goes through one formatter in `server/rest` and has the shape of Must 1, with `errors` as `[]` when empty.
8. Each request writes one JSON log line with `request_id`, `method`, `route` (the matched pattern, or a fixed value for none), `status`, `duration_ms`, `bytes`, `remote_addr`. The response carries `X-Request-Id` with the same id. A method outside the standard HTTP set is logged as a fixed value, not as sent. No header, body, query string, or token is logged.
9. A request whose declared `Content-Length` is over 64 KiB is answered 413 `request_too_large` before its body is read. Every request body is wrapped so reading past 64 KiB fails; turning that read failure into 413 happens in the JSON decoding the next tasks add, so this task needs no route that reads a body.
10. A handler panic is logged with its stack and answered 500 `internal_error` with no cause in the body when nothing was written yet; when output had started, the response is cut, not finished. The server keeps serving afterwards.
11. The server sets read header timeout 5 s, read timeout 15 s, write timeout 30 s, idle timeout 60 s, each a named constant beside the code that sets it, and logs its own errors through slog.
12. An interrupt and a SIGTERM go through one shutdown path, registered together: the server stops accepting, in flight requests get up to 15 s to finish, what remains is cut, the database closes, and the process exits 0 when everything finished in time and 1 otherwise. A listen failure such as a port in use exits 1 with a log line.
13. `go build ./...`, `go vet ./...`, and `bin/golangci-lint run ./...` pass. Then commit the work as one signed commit on `main`, following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, the only implementer, and you own the whole repository except `backlog/` (the lead's) and `~/go/bin/` (never touch it; build tools only into the repository's `bin/` with `GOBIN` set). Read `ARCHITECTURE.md` before you start.

Quoted from the user: "Shut down gracefully on an interrupt, with SIGTERM registered on the same path." "Never run a docker command here." "Libraries: modernc.org/sqlite, goose, and the standard library for the rest." Write no tests: the user asked for none.

Quoted from the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike." Search with `rg`; `grep` and `find` are refused.

Load the `meganeko-ai-workflows:coding-practices` skill and work from its Coder Card. For the problem body, load the `meganeko-ai-workflows:api` skill's Go reference.

### Change map

- **Responsibility.** `cmd/roombooking`: logger, config load, signal context, build, serve until stopped, close. `infrastructure/config`: reading and validating the variables. `infrastructure/sqlite`: opening the database with its pragmas. `app`: building the program. `server/rest`: the `http.Server` settings (built by app, run by cmd), routing, middleware, health and readiness handlers, the problem formatter.
- **Dependency.** cmd -> app, config. app -> config, sqlite, rest. rest imports no project package. No other edge; cmd never imports rest.
- **Boundary.** Environment strings to `config.Config` in config. HTTP to JSON and problem+json in rest. The connection string in sqlite.
- **Seam.** The binary, reached with `go run ./cmd/roombooking` (or the built exe) and HTTP requests.
- **Reuse.** Nothing exists yet. Library facilities: `signal.NotifyContext` for the signals, `http.Server.Shutdown` for the drain and `Close` for the cut, `http.MaxBytesReader` for the body limit, `ServeMux` method patterns for routing, `crypto/rand.Text` for request ids, `slog.NewJSONHandler` on stdout, `slog.NewLogLogger` for the server's `ErrorLog`, `net/url` for the DSN, `time.LoadLocation` with `time/tzdata` imported in cmd. `go doc time.LoadLocation` says `""` and `"UTC"` return UTC and `"Local"` returns Local.

### Function plan

`cmd/roombooking/main.go`

```go
func main() { os.Exit(run()) }

// run returns exitSuccess (0) or exitFailure (1).
func run() int
//   logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
//   cfg, err := config.Load(os.LookupEnv)            -> on error: log "configuration invalid" with err, return exitFailure
//   ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM); defer stop()
//   program, err := app.Build(ctx, cfg, logger)        -> on error: log, return exitFailure
//   defer closeProgram(program, logger)
//   if err := serveUntilStopped(ctx, program.Server); err != nil -> log, return exitFailure
//   return exitSuccess

func serveUntilStopped(ctx context.Context, server *http.Server) error
// Starts ListenAndServe in a goroutine that sends its result on a buffered channel.
// A listen error before ctx ends is returned. When ctx ends: Shutdown under a
// 15 s deadline (const shutdownGrace); on deadline, Close and return the error.
// http.ErrServerClosed from the goroutine is the normal end, not an error.

func closeProgram(program *app.Program, logger *slog.Logger)
// Calls program.Close and logs its error; the exit code is decided by run.
```

`infrastructure/config/config.go`

```go
type Config struct {
	Addr          string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
}

type LookupFunc func(name string) (string, bool)

// VariableError names one variable and why it was refused.
type VariableError struct{ Name, Reason string }
func (e *VariableError) Error() string

func Load(lookup LookupFunc) (Config, error)
// Reads every variable, collecting a *VariableError for each that is missing,
// empty, or invalid, and returns them joined with errors.Join. Never formats
// the admin password into an error.
```

`infrastructure/sqlite/sqlite.go`

```go
func Open(ctx context.Context, path string) (*sql.DB, error)
// open the pool with the DSN and ping it; on failure the pool is closed
// before the error returns.
func connectionString(path string) string   // built with net/url
```

`app/app.go`

```go
type Program struct {
	Server   *http.Server
	database *sql.DB
}
func Build(ctx context.Context, cfg config.Config, logger *slog.Logger) (*Program, error)
// sqlite.Open(ctx, cfg.DBPath); handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: db});
// rest.NewServer(cfg.Addr, handler, logger)
func (p *Program) Close() error
```

`server/rest/`

```go
// server.go
func NewServer(addr string, handler http.Handler, logger *slog.Logger) *http.Server

// routes.go
type ReadinessProbe interface{ PingContext(ctx context.Context) error }
type Dependencies struct {
	Logger    *slog.Logger
	Readiness ReadinessProbe
}
func NewHandler(deps Dependencies) http.Handler
// Builds the ServeMux with GET /healthz and GET /readyz, then wraps it,
// outermost first: assignRequestID, logRequest, recoverPanic, limitBody.

// middleware.go: one function per wrapper above, each func(http.Handler) http.Handler
// (logRequest and recoverPanic also take the logger).

// health.go
func handleHealth(w http.ResponseWriter, r *http.Request)
func handleReady(probe ReadinessProbe, logger *slog.Logger) http.HandlerFunc

// problems.go: ProblemCode values for the five codes this task uses,
// AppError, NewAppError, WriteProblem(w, r, err) as the only writer of an
// error response, and toAppError(err) holding the product error mapping
// (empty for now; later tasks add to it).
```

A function above that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Answer each Must by number with the command or request you ran and what came back. Must 3: the run for each variable case and its log line. Must 4: the query output that shows the pragmas on a second pool connection, and a run showing a second transaction waits for the first. Must 6, 8, 10: the request and its response or log line (a panic is shown through a scratch route in an ignored folder, deleted afterwards). Must 12: an interrupt run with a slow in flight request that finishes, and the exit code. Name the function that handles each What Breaks line for a server and a command, or why one does not apply. Give the commit hash and `git log --show-signature -1`.
