# Brief: E01/S02/T01 Config and startup

Read `ARCHITECTURE.md` first. Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written.

## Must

1. `config.Load` reads the variables of the Configuration default in `ARCHITECTURE.md`. Each of these stops the binary with exit code 1 and a line on stderr that contains the variable's name: `ROOMBOOKING_DB_PATH` missing; `ROOMBOOKING_TIME_ZONE` missing; `ROOMBOOKING_TIME_ZONE` not a known IANA name; `ROOMBOOKING_LISTEN_ADDR` without a host and port form; `ROOMBOOKING_LOG_LEVEL` not one of `debug`, `info`, `warn`, `error`; `ROOMBOOKING_ADMIN_EMAIL` missing; `ROOMBOOKING_ADMIN_PASSWORD` missing. When several are wrong, every one is named. Only presence is checked for the admin variables; their rules come in a later task.
   Test: `tests/server/startup_negative_test.go`, one table test over the binary built by the harness, one row per case above plus one row with two wrong variables; each row starts from a valid environment with one change, and observes the exit code and that stderr names the variable(s). Missing: without `config.Load`'s checks the binary starts and serves instead of exiting 1.
2. The binary loads the configured zone on a machine with no zone database, because `main.go` imports `time/tzdata`.
   Test: `tests/server/startup_positive_test.go`, the binary run with `ROOMBOOKING_TIME_ZONE=Europe/Berlin` and `GOROOT` set to an empty temp directory for the child process, so the zone database under GOROOT cannot be found, observing that `/readyz` answers 200. Missing: without the import the binary exits 1 naming `ROOMBOOKING_TIME_ZONE`. Show this by running the test once with the import commented out, and report that run.
3. Starting on a path with no file creates the database and applies every embedded migration; starting again on the same file applies none and succeeds. The first migration is `migrations/00001_baseline.sql`: an up step and a down step that change no schema (a statement with no effect), so the goose provider has a migration to run and creates its version table.
   Test: `tests/server/startup_positive_test.go`, `app.Build` twice on one temp file path, closing in between, observing by opening the file directly that the goose version table exists, records version 1 applied, and has the same row count after the second build. Missing: without `sqlite.Migrate` the table does not exist.
4. `GET /healthz` answers 200 with body `{"status":"ok"}` while the process runs. `GET /readyz` answers 200 `{"status":"ready"}` when the database answers a ping, and 503 problem+json with `code` `not_ready` when it does not.
   Test: positive file, a built program asked both routes, observing status and body. Negative file, a built program whose `App.Close` has been called, asked `/readyz`, observing 503, `Content-Type: application/problem+json`, and a body with `type`, `title`, `status` 503, `detail`, `code` `not_ready`. Missing: without the readiness ping the closed program answers 200.
5. Every connection the program opens runs with journal mode WAL, foreign keys on, and a busy timeout of 5000 ms, and every transaction begins immediate (a write lock at begin).
   Test: `infrastructure/sqlite/open_test.go` beside the code, since no route shows it: `sqlite.Open` on a temp file, then for several connections from the pool (hold more than one open at once), read `PRAGMA journal_mode`, `PRAGMA foreign_keys`, `PRAGMA busy_timeout`; and two transactions begun on two connections, where the second `BeginTx` waits for the first to commit rather than starting. Missing: with a plain `sql.Open` and no settings the pragmas read `delete`, `0`, `0`.
6. The binary logs JSON lines to stdout through `log/slog` at the configured level, and after listening logs one line with `msg` `listening` and an `addr` attribute holding the bound address (so `127.0.0.1:0` reports the real port).
   Test: covered by the harness, which reads that line to find the port for Musts 2 and 4 over the binary.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass. `go.mod` gains `modernc.org/sqlite` and `github.com/pressly/goose/v3` and nothing else directly. `.gitignore` also lists `/roombooking` and `/roombooking.exe`, the binary `go build` writes at the root.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task; the lead will then ask you to commit.

### Change map

Responsibility:
- `main.go`: `run` reads the environment, builds the logger, calls `app.Build`, listens, serves. Signals and graceful shutdown are a later task; for now `main` serves until killed.
- `infrastructure/config/config.go`: `Config`, `Load`, the variable names as constants.
- `infrastructure/sqlite/sqlite.go`: `Open`, `Migrate`.
- `migrations/migrations.go`: `FS`, the embedded `*.sql` files (none yet).
- `app/app.go`: `Dependencies`, `App`, `Build`.
- `server/rest/router.go`: `NewHandler`, route registration. `server/rest/health.go`: health and readiness handlers. `server/rest/problem.go`: the problem+json type and its one writer; later tasks extend it into the single error mapper.
- `tests/testapp/`: `New` (a built program behind `httptest.Server`, temp database, controllable clock), `Clock`, `BuildBinary` and `StartBinary` (build `roombooking` once per test package into a temp dir, run it with an environment, read stdout for the `listening` line, stop it on cleanup).

Dependency: main -> app, config, rest (rest unused by main for now); app -> config, sqlite, rest; sqlite -> migrations; test harness -> app, config. `rest` must not import `database/sql`, `sqlite`, or `app`: it declares the interface it needs.

Boundary: environment text -> `config.Config` (config converts; the zone becomes `*time.Location`, the level `slog.Level`). Ping failure -> problem+json (rest converts).

Seam: the binary for Musts 1, 2, 6; `app.Build` behind `httptest.Server` for Musts 3 and 4; `sqlite.Open` directly for Must 5.

Reuse: nothing exists yet. Library facilities: `net.SplitHostPort` for the address; `time.LoadLocation`; `slog.Level.UnmarshalText` for the level; `errors.Join` for several config errors; `embed.FS`; goose's provider API over an `fs.FS` (`goose.NewProvider` with the sqlite dialect) rather than its package level globals; the `modernc.org/sqlite` DSN facilities for pragmas and the immediate transaction lock (look them up in that package's docs or source; do not hand build the DSN by string joining, use `net/url` values or the driver's own facility).

### Function plan

`main.go`
- `func main()`: `os.Exit(run(context.Background(), os.LookupEnv, os.Stdout, os.Stderr))`.
- `func run(ctx context.Context, lookupEnv func(string) (string, bool), stdout, stderr io.Writer) int`: `config.Load(lookupEnv)`; on error print it to stderr and return 1. Build `slog.New(slog.NewJSONHandler(stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))`. `app.Build(ctx, cfg, app.Dependencies{Clock: time.Now, Random: rand.Reader, Logger: logger})`; on error log it and return 1. `net.Listen("tcp", cfg.ListenAddr)`; on error log and return 1. Log `listening` with `addr`. `http.Serve`-style serving through an `http.Server{Handler: a.Handler()}`; when it returns, `a.Close()`, return 0 on `http.ErrServerClosed`, else log and return 1.

`infrastructure/config`
- `type Config struct { ListenAddr string; DBPath string; Location *time.Location; AdminEmail string; AdminPassword string; LogLevel slog.Level }`
- `func Load(lookupEnv func(string) (string, bool)) (Config, error)`: applies defaults, checks each variable, returns `errors.Join` of one `*VariableError` per bad variable.
- `type VariableError struct { Name string; Reason string }` with `Error()` giving `"<Name>: <Reason>"`.

`infrastructure/sqlite`
- `func Open(ctx context.Context, path string) (*sql.DB, error)`: opens with the settings of Must 5 on every connection, pings; returns the ping or open error wrapped with the path.
- `func Migrate(ctx context.Context, db *sql.DB) error`: runs every pending migration from `migrations.FS`; returns goose's error wrapped.

`migrations`
- `var FS embed.FS` embedding `*.sql`, which holds `00001_baseline.sql` from Must 3.

`app`
- `type Dependencies struct { Clock func() time.Time; Random io.Reader; Logger *slog.Logger }`
- `type App struct` with unexported fields, `func (a *App) Handler() http.Handler`, `func (a *App) Close() error` (closes the database).
- `func Build(ctx context.Context, cfg config.Config, deps Dependencies) (*App, error)`: `sqlite.Open`, `sqlite.Migrate` (closing the database if it fails), `rest.NewHandler(rest.Dependencies{Readiness: db, Logger: deps.Logger})`.

`server/rest`
- `type Pinger interface { PingContext(ctx context.Context) error }`
- `type Dependencies struct { Readiness Pinger; Logger *slog.Logger }`
- `func NewHandler(deps Dependencies) http.Handler`: an `http.ServeMux` with `GET /healthz` and `GET /readyz`.
- `func writeProblem(w http.ResponseWriter, p problem)`: sets `Content-Type: application/problem+json`, the status, and the JSON body. `type problem struct { Type, Title string; Status int; Detail, Code string }` with JSON names `type`, `title`, `status`, `detail`, `code`. The `type` is `about:blank` for now. A failed ping is logged with its error at `warn` before the 503.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A file over 1000 lines is full, tests included." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

Quoted from the user: "Never run a docker command here."

## Report

Answer each Must by number: the test name that covers it and its result, and for Must 2 the run with the import removed. List the files created. Give the final output of the commands in Must 7.
