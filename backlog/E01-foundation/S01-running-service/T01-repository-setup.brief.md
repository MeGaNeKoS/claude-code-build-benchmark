# Brief: E01/S01/T01 Repository setup

## Must

1. The project root `F:\Programming\go\room-booking-5` is a git repository whose branch is `main`. `git config --local commit.gpgsign` is `true`. The existing global signing key is used; do not create or change keys.
2. `.git/info/exclude` lists `backlog/`, `ARCHITECTURE.md`, and `.claude/contract.md`. `.gitignore` is left with only `bin/` and the local SQLite files (`*.db`, `*.db-wal`, `*.db-shm`); it never lists `backlog/` or `ARCHITECTURE.md`.
3. `ARCHITECTURE.md` at the root has exactly the content of `backlog/architecture-draft.md`. Read the draft; do not edit anything under `backlog/`.
4. `go.mod` declares `module roombooking`, `go 1.26`, and `toolchain go1.26.11`. `go version` run in the root prints go1.26.11. It requires no third party module yet: `modernc.org/sqlite` and `github.com/pressly/goose/v3` arrive in the next task, when code first imports them, and no other third party module is ever added.
5. `bin/golangci-lint.exe` is golangci-lint v2, the latest release, built with go1.26.11 into this repository's `bin/`. `bin/golangci-lint version` shows it was built with go1.26.11. Record the version you built in the Libraries row for Lint in `ARCHITECTURE.md` (that one cell changes from "v2" to the exact version). Write down how you built it so it can be rebuilt; put that command in your report, not in a new file.
6. `~/go/bin/golangci-lint.exe` is untouched: its SHA-256 before you start and after you finish are equal.
7. One signed commit on `main` holds `.gitignore` and `go.mod` (and `go.sum` only if one exists). Its message follows the `meganeko-ai-workflows:git-command` skill; load that skill before committing. Nothing is pushed and no remote is added.

## Context

You are `repo-implementer`, the only implementer on this project, and you own the whole repository from now on. There is no other subagent. You must not touch `backlog/` (the lead owns it) or `~/go/bin/`.

Quoted from the user, for this work:

- "Use Go 1.26 and pin 1.26.11; the installed 1.22.5 downloads that toolchain."
- "Git: init on main, signed commits, no push."
- "The golangci-lint in ~/go/bin was built with an older Go and other projects use it, so leave it alone: to lint, build a copy with go1.26.11 into this repo's ignored bin folder and run that."
- "Never run a docker command here."

Quoted from the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." Also: when searching from a shell use `rg`; `grep`, `find`, `findstr` are refused.

The machine is Windows 11; both Git Bash and PowerShell are available.

## Report

Answer each Must by number with the command you ran and its output: `git branch --show-current`, `git config --local commit.gpgsign`, `cat .git/info/exclude`, `cat .gitignore`, `diff ARCHITECTURE.md backlog/architecture-draft.md` (expect only the Lint cell), `cat go.mod`, `go version`, `bin/golangci-lint version`, the build command, the two SHA-256 values of `~/go/bin/golangci-lint.exe`, and `git log --show-signature -1`. If go1.26.11 does not exist or will not download, stop and report that with the output; do not pick another version.
