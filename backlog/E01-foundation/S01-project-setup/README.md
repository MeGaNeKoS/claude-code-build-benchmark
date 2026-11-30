# Project setup

As the developer, I can build and lint the empty project with the pinned toolchain, in a git repository that keeps working notes out of history.

## Acceptance criteria

- `go version` run in the project root prints go1.26.11.
- The project is a git repository on branch `main`, with no remote.
- `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md` are listed in `.git/info/exclude`, not in `.gitignore`.
- `bin/` and SQLite database files are listed in `.gitignore`.
- `bin/golangci-lint` exists, reports it was built with go1.26.11, and runs clean on the project; `~/go/bin/golangci-lint` is unchanged.
- The first commit is signed.
