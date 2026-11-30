---
status: done
owner: roombooking-implementer
---

# Module, git, and lint

## Done when

- `go.mod` declares `go 1.26` and `toolchain go1.26.11`, and `go version` in the project root prints go1.26.11.
- `git init` on branch `main`; `git remote` prints nothing.
- `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, `.claude/contract.md`. `.gitignore` lists `bin/` and SQLite database files.
- `bin/golangci-lint` is built with go1.26.11; `bin/golangci-lint version` shows that Go version. A `.golangci.yml` selects the standard linter set, and the lint runs clean.
- `~/go/bin/golangci-lint` has the same size and modification time as before.
- One signed commit holds `go.mod`, `.gitignore`, `.golangci.yml`; `git log --show-signature -1` shows a good signature.

## Notes

The installed Go is 1.22.5; it downloads go1.26.11 through the `toolchain` line. If signing is not configured on this machine, the task is blocked on the user, not worked around.
