# Brief: E01/S02/T01 Start, serve, stop

## Must

1. `go run ./cmd/roombooking` with `ROOMBOOKING_DB_PATH`, `ROOMBOOKING_TIMEZONE`, `ROOMBOOKING_ADMIN_EMAIL`, `ROOMBOOKING_ADMIN_PASSWORD` set listens on `ROOMBOOKING_ADDR`, default `127.0.0.1:8080`.
2. Each of these stops startup with exit code 1 and one log line naming the variable: any required variable missing or empty; a `ROOMBOOKING_TIMEZONE` that `time.LoadLocation` refuses, and also the values `Local` and the empty string (which `time.LoadLocation` accepts but the rule excludes); a `ROOMBOOKING_ADDR` that `net.SplitHostPort` refuses or whose port is not a number from 0 to 65535. The admin email and password are only checked for presence here.
3. `time/tzdata` is embedded, so a zone such as `Europe/Berlin` loads on a machine with no zone database.
4. The database file opens in WAL mode, with foreign keys on, a 5000 ms busy timeout, and at most one open connection. Prove each pragma by querying it back on the open connection and report the values.
5. Goose migrations embedded from `migrations/` run at startup. A first start on a new file applies them; a second start on the same file applies none. A migration that fails stops startup with exit code 1 and leaves no part of itself applied. This task adds no table: the one migration it adds is a baseline that creates nothing.
6. `GET /healthz` answers 200. `GET /readyz` answers 200 when a database ping succeeds and 503 problem+json with code `storage_unavailable` when it fails. Neither needs a token.
7. Every error response is RFC 9457 problem+json, written by one function, with `type` (`urn:roombooking:problem:<kebab code>`), `title`, `status`, `detail`, `instance` (`/problems/<request id>`), `code`, `request_id`, and `errors` (always an array). A 401 also carries `WWW-Authenticate: Bearer`. An error that is not a typed application error is logged with its cause and answered as 500 `internal_error`, with none of the cause in the body.
8. An unknown path answers 404 `not_found`; a known path with a wrong method answers 405 `method_not_allowed` with an `Allow` header; both problem+json.
9. A request whose declared `Content-Length` is over 16 KiB answers 413 `payload_too_large` problem+json without reading the body; every request body is wrapped so reading past 16 KiB fails.
10. A handler panic is logged with its stack and the request id. When no response has started, the client gets 500 `internal_error` problem+json; when it has, the connection is cut, never finished as a success. The next request is served.
11. Every request gets a random request id, returned in the `X-Request-Id` response header. An incoming `X-Request-Id` is ignored.
12. One JSON log line per request on stdout, with `request_id`, `method`, `path` (no query, cut to 256 bytes), `status`, `duration_ms`, `bytes`. No body, header value, token, or password is ever logged.
13. The HTTP server reads headers within 5 s, the whole request within 10 s, writes the response within 30 s, closes idle connections after 60 s, and accepts at most 16 KiB of headers.
14. An interrupt or SIGTERM, both registered through one `signal.NotifyContext`, stops accepting connections and gives requests in flight 15 s to finish. Exit code 0 when they finish; when the 15 s run out, what is left is cut, it is logged, and the exit code is 1. The database is closed on every exit path after it opened.
15. A listen failure, such as the port in use, is logged and exits 1.
16. `app.Build` takes a context, the config, a clock, and a logger, and returns the program; `cmd` only calls it, so behavior tests can start the same program.
17. `go build ./...`, `go vet ./...`, and `bin/golangci-lint run ./...` pass. One signed commit holds the task's files.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` at the root is the approved map: read it in full first. Its Runtime and Errors decisions bind this task.

### Change map

- **Responsibility.** `cmd/roombooking/main.go`: process start, signals, serve, shutdown. `app/app.go`: builds the program. `infrastructure/config/config.go`: reads and checks environment variables. `infrastructure/sqlite/sqlite.go`: opens the database and runs migrations. `migrations/migrations.go` embeds the `.sql` files beside it; `migrations/00001_baseline.sql` creates nothing. `server/rest/`: `server.go` (the `http.Server` and its limits), `router.go` (the mux and the middleware chain), `middleware.go` (request id, request log, panic recovery, body limit), `problem.go` (problem codes, `AppError`, the one writer, the product error mapping, empty for now), `health.go` (health and readiness).
- **Dependency.** cmd -> app, config. app -> rest, config, sqlite. sqlite -> migrations. rest imports no project package: readiness reaches it as an interface it declares, which `*sql.DB` satisfies. No other edge.
- **Boundary.** Environment variables become `config.Config` in config. Errors become problem+json in `server/rest/problem.go` only.
- **Seam.** The running process, through `cmd/roombooking`, and `app.Build` for anything that starts the program.
- **Reuse.** Nothing exists yet. Library facilities: `os.LookupEnv`, `time.LoadLocation`, `net.SplitHostPort`, `strconv.Atoi`; `database/sql` with driver `modernc.org/sqlite`; `github.com/pressly/goose/v3` with an `embed.FS` (look up its provider API in the module source; do not assume it); `net/http` `ServeMux` method patterns, `http.MaxBytesReader`, `http.Server.Shutdown`, `http.ErrAbortHandler`; `os/signal.NotifyContext`, `syscall.SIGTERM`; `log/slog` JSON handler; `crypto/rand` for request ids; `runtime/debug.Stack`.

### Function plan

Top functions, as the calls they make, in order:

```go
// cmd/roombooking/main.go
func main() { os.Exit(run()) }

func run() int {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.Load(os.LookupEnv)
	// err: log it (its message names the variable), return 1
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	program, err := app.Build(ctx, cfg, app.SystemClock{}, logger)
	// err: log, return 1
	defer program.Close() // its error is logged
	server := rest.NewServer(cfg.Addr, program.Handler)
	return serveUntilStopped(ctx, server, logger)
}

// serveUntilStopped runs the server in a goroutine whose ListenAndServe error comes back on a channel.
// Listen failure: log, return 1. ctx done: shutDownGracefully. Returns the exit code.
func serveUntilStopped(ctx context.Context, server *http.Server, logger *slog.Logger) int

// shutDownGracefully calls Shutdown with a 15 s deadline (named constant); past it, Close, log, return 1; else 0.
func shutDownGracefully(server *http.Server, logger *slog.Logger) int
```

```go
// infrastructure/config/config.go
type Config struct {
	Addr          string
	DBPath        string
	Location      *time.Location
	AdminEmail    string
	AdminPassword string
}

// Load reads every variable; the first failure returns an error naming the variable.
func Load(lookup func(string) (string, bool)) (Config, error)

func readRequired(lookup func(string) (string, bool), name string) (string, error)
func parseAddr(raw string) (string, error)
func parseLocation(raw string) (*time.Location, error)

// VariableError names the variable and why it was refused. Missing and invalid are both this type.
type VariableError struct{ Name, Reason string }
```

```go
// infrastructure/sqlite/sqlite.go
// Open opens the file with the pragmas and one connection, pings it, runs migrations; on any failure the db is closed before returning.
func Open(ctx context.Context, path string) (*sql.DB, error)

func openDatabase(path string) (*sql.DB, error)
func applyMigrations(ctx context.Context, db *sql.DB) error
```

```go
// app/app.go
type Clock interface{ Now() time.Time }
type SystemClock struct{}
func (SystemClock) Now() time.Time

type Program struct {
	Handler http.Handler
	db      *sql.DB
}
func (p *Program) Close() error

// Build opens the database through sqlite.Open and builds the rest handler. The clock is unused until E02.
func Build(ctx context.Context, cfg config.Config, clock Clock, logger *slog.Logger) (*Program, error)
```

```go
// server/rest
type ReadinessChecker interface{ PingContext(ctx context.Context) error }
type Dependencies struct {
	Logger    *slog.Logger
	Readiness ReadinessChecker
}

func NewServer(addr string, handler http.Handler) *http.Server // limits from Must 13 as named constants
func NewHandler(deps Dependencies) http.Handler                 // mux routes, then assignRequestID -> logRequests -> recoverPanics -> limitBodies -> mux

func assignRequestID(next http.Handler) http.Handler
func logRequests(logger *slog.Logger, next http.Handler) http.Handler
func recoverPanics(logger *slog.Logger, next http.Handler) http.Handler
func limitBodies(next http.Handler) http.Handler

func requestIDFrom(ctx context.Context) string

type ProblemCode struct{ Code, Title, Type string; Status int }
type FieldError struct{ Field, Code, Detail string } // JSON: field, code, detail
type AppError struct{ ProblemCode ProblemCode; Detail string; FieldErrors []FieldError }
func (e *AppError) Error() string
func NewAppError(code ProblemCode, detail string, fieldErrors ...FieldError) *AppError
func WriteProblem(w http.ResponseWriter, r *http.Request, err error) // the only error writer; calls toAppError
func toAppError(err error) error                                      // product error mapping; empty until E02

func handleHealth(w http.ResponseWriter, r *http.Request)
func readinessHandler(checker ReadinessChecker) http.HandlerFunc
```

Problem codes this task defines: `request_invalid` 400, `not_found` 404, `method_not_allowed` 405, `payload_too_large` 413, `storage_unavailable` 503, `internal_error` 500. Later tasks add theirs to the same file.

How `ServeMux` reports its own 404 and 405 is for you to find by running it; the result Must 8 states is what holds. The logged status and byte count come from a wrapper around the `ResponseWriter`, which also tells recoverPanics whether output has started. A later task decodes JSON bodies; a read past the limit there returns `*http.MaxBytesError`, which will map to 413.

### Rules

From the user, this session: "Never run a docker command here." "Git: init on main, signed commits, no push." "Shut down gracefully on an interrupt, with SIGTERM registered on the same path." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Load the `meganeko-ai-workflows:coding-practices` skill's coder card before writing, and `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number. For 1, 2, 4, 5, 6, 8, 9, 10, 14, 15, give the command you ran and what it printed. For each What Breaks line under "A Server That Accepts Requests", "A Command", "Work Started Alongside Its Caller", and "A Duty Owed On Every Exit", name the function that handles it, or say why it does not apply.
