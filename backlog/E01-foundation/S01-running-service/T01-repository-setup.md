---
status: done
---

# Repository setup

## Done when

- `git init` on branch `main`; `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, `.claude/`.
- `ARCHITECTURE.md` at the root holds the approved text of `backlog/ARCHITECTURE.draft.md`, and the draft is deleted.
- `go.mod` declares module `roombooking`, `go 1.26`, `toolchain go1.26.11`; `go version` run in the repo reports go1.26.11.
- `.gitignore` lists `bin/`. `golangci-lint` v2 is built with go1.26.11 into `bin/`, a `.golangci.yml` is committed, and `bin/golangci-lint run` passes on the repo.
- One signed commit exists on `main`; `git log --show-signature -1` shows a good signature. Nothing is pushed.

## Notes

The `golangci-lint` in `~/go/bin` was built with an older Go and other projects use it: never run, rebuild, or overwrite it. No docker command is run.
