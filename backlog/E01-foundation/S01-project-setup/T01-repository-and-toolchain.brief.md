# Brief: E01/S01/T01 Repository and toolchain

## Must

1. `go.mod` declares module `roombooking`, `go 1.26`, and `toolchain go1.26.11`. Running `go version` in the repository root with the installed go1.22.5 reports go1.26.11.
2. `go.mod` requires no module. `modernc.org/sqlite` and `github.com/pressly/goose/v3` are the only modules the project will ever add, and they arrive with the code that uses them in later tasks, not now.
3. golangci-lint v2, latest v2 release, is built with go1.26.11 into `bin/` at the repository root. The exact version built replaces the text "version recorded in the setup task" in the Lint row of the Libraries table in `ARCHITECTURE.md`. `~/go/bin/golangci-lint.exe` has the same size and modification time after the task as before it: record both before you start and report them.
4. `.golangci.yml` (v2 format) at the root enables the standard linters plus `errorlint`, `gosec`, `bodyclose`, `sqlclosecheck`, `rowserrcheck`, `noctx`, and `contextcheck`. `bin/golangci-lint run ./...` passes.
5. `.gitignore` lists `bin/`, `*.db`, `*.db-wal`, `*.db-shm`. `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, and `.claude/contract.md`. `.gitignore` does not mention those three.
6. `ARCHITECTURE.md` at the root is a copy of `backlog/ARCHITECTURE.draft.md`, changed only as Must 3 says.
7. The repository is initialized with `main` as its branch. The first commit holds `go.mod`, `.gitignore`, `.golangci.yml`, and `main.go`, is signed, and `git log --show-signature -1` verifies it. `git remote` prints nothing. If signing is not configured on this machine (no `user.signingkey` or the signature does not verify), do not commit unsigned and do not change git config: stop and report what is missing.
8. `main.go` is `package main` with a `main` function that returns at once; `go build ./...` and `go vet ./...` pass.
9. No docker command is run. Nothing is pushed.

## Context

You are `repo-implementer`, the only specialist, and you own the whole repository at `F:\Programming\go\room-booking-3` and its git index. Later tasks come to you as briefs beside their tickets.

Do not edit anything under `backlog/`; it is the lead's. Do not touch `~/go/bin` or any global git or Go config.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure."

Quoted from the user: "Use Go 1.26 and pin 1.26.11; the installed 1.22.5 downloads that toolchain. The golangci-lint in ~/go/bin was built with an older Go and other projects use it, so leave it alone: to lint, build a copy with go1.26.11 into this repo's ignored bin folder and run that." and "Git: init on main, signed commits, no push." and "Never run a docker command here."

Load the `git-command` skill before any git command that changes the repository.

## Report

Answer each Must by number with the command you ran and its output (or the file content for 4 to 6). Give the golangci-lint version built and the before and after size and modification time of `~/go/bin/golangci-lint.exe`. Give the commit hash.
