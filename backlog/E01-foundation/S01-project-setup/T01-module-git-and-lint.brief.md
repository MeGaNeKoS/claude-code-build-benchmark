# Brief: E01/S01/T01 Module, git, and lint

## Must

1. `ARCHITECTURE.md` exists at the project root with the exact content of `backlog/architecture-draft.md` (byte for byte). Leave the draft where it is.
2. `go.mod` at the root declares module `roombooking`, `go 1.26`, and `toolchain go1.26.11`. `go version` run in the project root prints go1.26.11.
3. The project is a git repository on branch `main` (`git init -b main`). `git remote` prints nothing. Nothing is pushed.
4. `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, `.claude/contract.md`. None of these is in `.gitignore`.
5. `.gitignore` lists `bin/` and SQLite database files (`*.db`, `*.db-wal`, `*.db-shm`, `*.sqlite`, `*.sqlite-wal`, `*.sqlite-shm`).
6. `bin/golangci-lint` (with `.exe` as Windows needs) is built with go1.26.11 from the latest golangci-lint v2 release, pinned to that exact version tag. `bin/golangci-lint version` shows go1.26.11. Report the tag.
7. `.golangci.yml` at the root is a v2 config that selects the standard linter set; `bin/golangci-lint config verify` passes. `bin/golangci-lint run ./...` is run and its full output reported, exit code included.
8. `~/go/bin/golangci-lint.exe` has the same size and modification time after the task as before it. Record both before you start and report both values.
9. One signed commit on `main` holds exactly `go.mod`, `.gitignore`, `.golangci.yml` (and `go.sum` if one exists). `git log --show-signature -1` shows a good signature. If signing is not configured on this machine, stop before committing and report what is missing; do not commit unsigned and do not configure signing yourself.

## Context

You are `roombooking-implementer`, the only specialist on this project. You own the whole repository, including the git index and every commit. The lead owns `backlog/`: do not edit anything under it.

The user's words, quoted from this session: "The golangci-lint in ~/go/bin was built with an older Go and other projects use it, so leave it alone: to lint, build a copy with go1.26.11 into this repo's ignored bin folder and run that." "Git: init on main, signed commits, no push." "Never run a docker command here."

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."

Load the `meganeko-ai-workflows:git-command` skill before the commit. The installed Go is 1.22.5; it fetches go1.26.11 through the `toolchain` line. This task writes no Go source.

## Report

Answer each Must by number, with the command you ran and its output for 2, 3, 6, 7, 8, 9.
