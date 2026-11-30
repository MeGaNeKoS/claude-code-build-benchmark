---
status: done
owner: repo-implementer
---

# T01 Repository and toolchain

## Done when

- `go.mod` declares module `roombooking`, `go 1.26`, and `toolchain go1.26.11`; `go version` run in the repository with the installed 1.22.5 reports go1.26.11.
- `go.mod` requires no module except `modernc.org/sqlite` and `github.com/pressly/goose/v3` and what they pull in; neither is required before code uses it.
- golangci-lint v2 is built with go1.26.11 into `bin/`, and the version built is written into the Libraries row of `ARCHITECTURE.md`. `~/go/bin/golangci-lint.exe` is unchanged: same size and modification time as before the task.
- `.golangci.yml` exists, and `bin/golangci-lint run` passes on the repository.
- `.gitignore` lists `bin/` and SQLite database files (`*.db`, `*.db-wal`, `*.db-shm`). `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md`.
- `ARCHITECTURE.md` at the root is `backlog/ARCHITECTURE.draft.md` as approved.
- `git init` on `main`; the first commit is signed and `git log --show-signature` verifies it; `git remote` prints nothing. If signing is not set up on this machine, the task is blocked and says so rather than committing unsigned.
- `main.go` builds and exits 0; no docker command was run.
