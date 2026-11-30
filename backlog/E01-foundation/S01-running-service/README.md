# Running service

As the operator, I can configure the service from the environment, start it, check it is healthy and ready, and stop it without cutting requests short.

## Acceptance criteria

- `go build ./...`, `bin/golangci-lint run`, and `go test -race ./...` pass, with go1.26.11 as the toolchain in use.
- With every required variable set, the binary migrates the database, then listens; `GET /healthz` and `GET /readyz` answer 200.
- With a required variable missing or invalid, the binary exits nonzero and its output names the variable.
- On an interrupt the binary stops within the shutdown grace period with exit code 0, and readiness answers 503 while it drains; SIGTERM is registered on the same path.
- Every request produces one JSON log line with request ID, method, route pattern, status, bytes, and duration.
- An unknown route, a body over 64 KiB, and a handler panic each get a problem+json response with a stable `code`.
- The repository is on `main` with one signed commit per accepted task, nothing pushed, and `ARCHITECTURE.md`, `backlog/`, `.claude/` listed in `.git/info/exclude`.
