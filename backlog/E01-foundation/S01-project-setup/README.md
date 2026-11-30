# S01 Project setup

As the developer, I can build, lint, and test the project with the pinned toolchain and commit to a signed git history, without touching the tools other projects use.

## Acceptance criteria

- `go version` inside the repository reports go1.26.11.
- `go build ./...`, `go vet ./...`, `bin/golangci-lint run`, and `go test ./...` all pass.
- The repository is on `main`, its commits are signed and verify, and it has no remote.
- `ARCHITECTURE.md` at the root holds the approved architecture, and the agents' working files are excluded from git.
