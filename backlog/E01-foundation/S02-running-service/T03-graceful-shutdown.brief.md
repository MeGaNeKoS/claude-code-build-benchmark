# Brief: E01/S02/T03 Graceful shutdown

Read `ARCHITECTURE.md` first. Load the `coding-practices` skill and work from its coder card. This brief replaces every earlier version: re-read it whole. Keep the code already in the tree where it matches this brief (`run`, `serve`, `BeginShutdown`, the readiness flag, the interrupt helpers); `main.go`'s `serve` was traced and drains correctly. See each new test fail before its code exists, or for code already written, with that code removed, and say so in the report.

## Must

1. The process subscribes to `os.Interrupt` and `syscall.SIGTERM` in one `signal.NotifyContext` call, and both lead to the same shutdown path.
   Test: none can deliver SIGTERM here (the user: "A test here can deliver an interrupt to a child process but not SIGTERM, so test graceful shutdown with the interrupt and register SIGTERM on the same path."). Report the line.
2. On an interrupt the binary stops: it exits 0, logs one line with `msg` `stopped`, and afterwards its port refuses connections.
   Test: `tests/server/shutdown_positive_test.go`, `TestInterruptStopsBinaryCleanly`: start the binary through `testapp.StartBinary`, answer one `GET /healthz` so it is serving, send the interrupt through the harness helper, observing exit code 0 under a 20 s test limit, a `stopped` line on stdout after the `listening` line, and a dial to its port failing. Missing: with the signal not subscribed, the process does not stop on the interrupt (on Windows the console event kills it with a nonzero code, elsewhere the default handler does) and the test fails. Delete the old `TestInterruptFinishesInFlightRequestThenExitsWithStoppedLine`; its partial header case cannot be drained by `net/http`.
3. A request whose handler is running when shutdown begins gets its full response, and `serve` returns nil after that response.
   Test: `main_test.go`, `TestServeDrainsRequestWhoseHandlerIsRunning`: `serve` over a local listener with a handler that signals a channel when entered and then waits for a release channel before writing 200 and a body; the test sends the request, waits for the entered signal (under a limit), cancels `serve`'s context, checks `serve` has not returned yet, closes release, and observes the full 200 with its body and `serve` returning nil, both under a limit. Missing: with `serve` returning at once when its context ends (no `Shutdown`), the client's request fails.
4. Once shutdown has started, `/readyz` answers 503 `not_ready` while the database is still open; a program not shutting down answers 200.
   Test: existing `TestReadinessAnswersNotReadyOnlyAfterShutdownBegins`.
5. Draining is bounded by `shutdownGrace` (15 s, a named constant): a handler still running when the grace given to `serve` ends is cut, and `serve` still returns.
   Test: existing `TestServeCutsRequestsStillRunningAfterGrace`; report it failing with the `server.Close` fallback removed.
6. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass, and `go test -race -run 'TestInterruptStopsBinaryCleanly|TestServeDrainsRequestWhoseHandlerIsRunning' -count=20 ./tests/server/ .` passes every run.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `main.go` owns signal subscription and the serve and drain sequence; `app` owns `BeginShutdown`; `server/rest` reads the shutting down flag. All already exist; this task changes tests and anything they show wrong.

Dependency, Boundary: none new.

Seam: the binary for Must 2; `serve` in package `main` for Musts 3 and 5, because no route can hold a request open; `testapp.New` for Must 4.

Reuse: `serve`, `shutdownGrace`, `run`, `App.BeginShutdown`, `testapp.StartBinary`, the interrupt helpers in `tests/testapp/interrupt_windows.go` and `interrupt_other.go`, the existing tests named above.

Fact the plan rests on, read in go1.26.11 `net/http/server.go`: after `readRequest` returns, `conn.serve` returns without calling the handler when `c.server.shuttingDown()` is true; `Shutdown` waits for every connection that is not idle, so a handler already running finishes and its response is written.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run that shows it tests something. Give the `-count=20` result and the final output of the commands in Must 6. List the files changed.
