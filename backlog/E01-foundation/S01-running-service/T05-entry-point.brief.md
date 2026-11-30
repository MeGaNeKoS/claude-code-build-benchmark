# Brief: E01/S01/T05 Entry point

## Must

1. The binary built from `cmd/server`, started with every required variable set and `ROOMBOOKING_LISTEN_ADDR=127.0.0.1:0`, opens and migrates the database, starts listening, logs one JSON line with `msg` `listening` and `addr` holding the bound address, and answers `GET /readyz` with 200 at that address.
   Test: build the binary into `t.TempDir()`, start it as a child with a temporary database path and the other required variables, read its stdout until the `listening` line under a 10 s limit, then request `/readyz`; observe 200.
   Missing: no `listening` line, or no answer.
2. Sent an interrupt while idle, the binary exits with code 0 within 5 s, and its log holds a line saying shutdown completed.
   Test: continue Must 1's child; deliver an interrupt; wait for exit under a 25 s limit; observe exit code 0 within 5 s of the signal.
   Missing: the process keeps running, or exits nonzero.
3. Interrupt and SIGTERM reach the same shutdown path: `main` registers both on one `signal.NotifyContext`.
   Check: `rg -n 'NotifyContext' cmd/server` shows one call naming `os.Interrupt` and `syscall.SIGTERM`.
4. A required variable missing makes the binary exit nonzero, and its stderr names the variable, before anything listens or any database file is created.
   Test: start the built binary without `ROOMBOOKING_TIMEZONE`; observe a nonzero exit, stderr containing `ROOMBOOKING_TIMEZONE`, and no file at the configured database path.
   Missing: exit 0, or the file exists.
5. A database path that cannot be opened (an existing directory) makes the binary exit nonzero with the cause logged.
   Test: start with `ROOMBOOKING_DB_PATH` set to a temporary directory; observe a nonzero exit and a log line at error level.
   Missing: exit 0.
6. When the stop context ends, readiness turns to draining before the server stops accepting, and a request in flight finishes with its response.
   Test: inside the package, `serving.untilStopped` with a listener on `127.0.0.1:0`, a real `rest.Readiness` whose check returns nil, and a server whose handler, for a slow test route, waits until the test cancels the context, then calls `rest.NewHandler` built on that same readiness in process (`ServeHTTP` on a recorder for `GET /readyz`) until it answers 503, under a 5 s limit, then answers 200; send the slow request, cancel the context, and observe the slow response is 200, the in process readiness answered 503, and `untilStopped` returns nil.
   Missing: readiness still answers 200 during the drain, or the slow request is cut.
7. A request still running when the grace period ends is cut, and `untilStopped` returns an error saying the grace period was exceeded, within the grace period plus 1 s.
   Test: inside the package, `untilStopped` with a 200 ms grace and a handler that blocks until the test ends; send a request, cancel the context; observe the return error, the elapsed time under 1.2 s, and the client's request failing.
   Missing: `untilStopped` waits for the handler.
8. The listen address already in use makes `run` return an error before anything is served.
   Test: hold a listener on `127.0.0.1:0`, call `run` with that address; observe an error.
   Missing: `run` returns nil or hangs.
9. The configured logger is also the process default (`slog.SetDefault`), so the lines `server/rest` writes through `slog.Default()` are JSON at the configured level.
   Test: in Must 1's child, request `GET /nope`; observe nothing on stdout that is not a JSON line.
10. The database closes on every exit of `run` after it opened, an error exit included.
   Check: the close is registered with `defer` right after a successful open, and its error is logged.
11. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit on `main`, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` at the root is the approved map. Skill files are on disk under `C:\Users\MeGaNeKo\.claude-kokage\plugins\cache\meganeko-workflows\meganeko-ai-workflows\3737eac1611d\plugins\meganeko-ai-workflows\skills\`; besides the coder card, read `coding-practices\references\areas\backend\composition-and-lifecycle.md` and `coding-practices\references\areas\backend\what-breaks.md` (A Server That Accepts Requests, Work Started Alongside Its Caller, A Command).

Change map:
- Responsibility: `cmd/server/` (module in `ARCHITECTURE.md`) owns wiring, startup order, signals, and shutdown. `main.go` holds `main` and `run`; `serve.go` holds `serving` and `untilStopped`.
- Dependency: `cmd -> config, sqlite, rest`, all listed in `ARCHITECTURE.md`. Nothing imports cmd.
- Boundary: the process environment reaches the code only through `os.LookupEnv` passed to `config.Load`.
- Seam: the built binary as a child process for Musts 1, 2, 4, 5; `run` for Must 8; `serving.untilStopped` in package tests for Musts 6 and 7.
- Reuse: `config.Load`, `config.LookupFunc`, `config.Error` (`infrastructure/config/config.go`, `errors.go`); `sqlite.Open` (`infrastructure/sqlite`); `rest.NewHandler`, `rest.Dependencies`, `rest.NewReadiness`, `rest.Readiness.StartDraining`, `rest.NewHTTPServer` (`server/rest`); `(*sql.DB).PingContext` as the readiness check; `signal.NotifyContext`; `(*http.Server).Serve`, `Shutdown`, `Close`; `net.Listen`; `slog.NewJSONHandler`.

Function plan, in fill order:

```go
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.LookupEnv, os.Stdout)
	stop()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, lookup config.LookupFunc, logOutput io.Writer) error {
	cfg, err := config.Load(lookup)
	if err != nil {
		return err
	}
	logger := newLogger(logOutput, cfg.LogLevel)
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		logger.Error("database not opened", "error", err)
		return err
	}
	defer closeDatabase(logger, db)
	listener, err := net.Listen("tcp", cfg.ListenAddr)
	if err != nil {
		return err
	}
	readiness := rest.NewReadiness(db.PingContext)
	handler := rest.NewHandler(rest.Dependencies{Logger: logger, Readiness: readiness})
	srv := serving{server: rest.NewHTTPServer(cfg.ListenAddr, handler), listener: listener, readiness: readiness, logger: logger, grace: shutdownGrace}
	return srv.untilStopped(ctx)
}

type serving struct {
	server    *http.Server
	listener  net.Listener
	readiness *rest.Readiness
	logger    *slog.Logger
	grace     time.Duration
}

func (s serving) untilStopped(ctx context.Context) error
```

- `newLogger(output io.Writer, level slog.Level) *slog.Logger`: JSON handler at that level.
- `closeDatabase(logger *slog.Logger, db *sql.DB)`: closes and logs a close error at error level.
- `untilStopped`: logs `listening` with the listener's address; serves on the listener in a goroutine whose result it always receives; on a serve error before the context ends, returns it; when the context ends, calls `StartDraining`, then `Shutdown` with a context bounded by `grace`; when that deadline passes, calls `Close` and returns an error saying the grace period was exceeded; logs `shutdown completed` on a clean stop and returns nil.
- `shutdownGrace` is a named constant of 20 s.

How a test delivers an interrupt to a child process on this machine is yours to find by running it. The user's words: "A test here can deliver an interrupt to a child process but not SIGTERM, so test graceful shutdown with the interrupt and register SIGTERM on the same path."

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Never run a docker command here." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Say how the interrupt reaches the child. Give the commit hash and the output of `git verify-commit HEAD`.
