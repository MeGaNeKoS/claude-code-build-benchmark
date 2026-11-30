# S01 Running service

As the operator, I can build the service, lint it, start it with configuration, check that it is alive and ready, read its request logs, and stop it without cutting requests short.

## Acceptance criteria

- The repository is a git repository on `main` with signed commits and no remote push.
- `go version` run inside the repository reports go1.26.11.
- `bin/golangci-lint` is built with go1.26.11, runs clean on the repository, and `~/go/bin/golangci-lint` is unchanged.
- Started with valid configuration, the service creates the SQLite file with its pragmas and answers `GET /healthz` and `GET /readyz` with 200.
- Started with a configuration variable missing or invalid, it exits nonzero and names the variable.
- Each request produces one JSON log line with the fields the architecture document lists.
- An interrupt or SIGTERM lets an in flight request finish, then the process exits 0.
