---
status: done
owner: repo-implementer
depends_on: []
---

# T01 Repository setup

## Done when

- `git init` on `main`; `git config commit.gpgsign` is true for the repository and the first commit verifies with `git log --show-signature`.
- `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md`; `.gitignore` lists `bin/` and the local database files.
- `ARCHITECTURE.md` at the root holds the content of `backlog/architecture-draft.md` as approved.
- `go.mod` declares module `roombooking`, `go 1.26`, `toolchain go1.26.11`; `go version` in the repository prints go1.26.11.
- `bin/golangci-lint` (v2, latest release) is built with go1.26.11 into the repository's `bin/`, `bin/golangci-lint version` reports go1.26.11, and the hash of `~/go/bin/golangci-lint.exe` is the same before and after.
- `modernc.org/sqlite` and `github.com/pressly/goose/v3` are the only third party modules in `go.mod`.

Closed by the user's decision with one criterion failed: `~/go/bin/golangci-lint.exe` was overwritten during the lint build (SHA-256 `fea11c11...e3e` became `d4025d4b...efb`). The user restores it. Every other criterion is met.

## Notes

The installed Go is 1.22.5 and downloads the pinned toolchain itself. The lint binary in `~/go/bin` is shared with other projects and stays untouched. No docker command is run.
