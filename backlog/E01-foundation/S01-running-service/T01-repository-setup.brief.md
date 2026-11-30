# Brief: E01/S01/T01 Repository setup

## Must

1. `git init` in `F:\Programming\go\room-booking-2` with the initial branch named `main`. `.git/info/exclude` lists `ARCHITECTURE.md`, `backlog/`, and `.claude/`, one per line. These three are never staged or committed, and `.gitignore` does not list them.
2. `ARCHITECTURE.md` at the repository root holds the text of `backlog/ARCHITECTURE.draft.md` byte for byte, except that the Libraries row for Lint names the exact golangci-lint version you built (Must 5). Then `backlog/ARCHITECTURE.draft.md` is deleted.
3. `go.mod` declares `module roombooking`, `go 1.26`, and `toolchain go1.26.11`. Running `go version` inside the repository prints `go1.26.11`. Do not install or change any Go elsewhere on the machine; the installed go1.22.5 downloads the toolchain by itself.
4. `.gitignore` lists `bin/` and nothing that Must 1 puts in the exclude file.
5. `golangci-lint` v2, at the latest v2 release you find, is built with go1.26.11 into `bin/` of this repository. `.golangci.yml` with `version: "2"` is committed and enables the standard linter set. `bin/golangci-lint version` reports that it was built with go1.26.11.
6. `bin/golangci-lint run ./...` exits 0. If it refuses only because the repository holds no Go package yet, report its exact output instead; the lint check then first applies at the next task.
7. One commit on `main` holds `go.mod`, `.gitignore`, and `.golangci.yml`, and nothing else. It is signed: `git verify-commit HEAD` succeeds. Nothing is pushed and no remote is added.

## Context

You are `repo-implementer`, the only specialist on this project, and you own every file in the repository except `backlog/`, which belongs to the lead. Read `backlog/ARCHITECTURE.draft.md` in full before starting; it is the approved architecture. Load the `meganeko-ai-workflows:git-command` skill before running git commands that change the repository, and the `safe-bash` skill before any Bash call it covers.

Do not touch:
- The golangci-lint in `~/go/bin`. The user's words: "The golangci-lint in ~/go/bin was built with an older Go and other projects use it, so leave it alone: to lint, build a copy with go1.26.11 into this repo's ignored bin folder and run that."
- Docker. The user's words: "Never run a docker command here."
- Any remote. The user's words: "Git: init on main, signed commits, no push."

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike. Use commas, periods, semicolons, parentheses, or restructure." And: "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`. `grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe."

## Report

Answer each Must by number with the command you ran and its output (the relevant lines): `git branch --show-current`, `cat .git/info/exclude`, `go version`, `bin/golangci-lint version`, `bin/golangci-lint run ./...`, `git show --stat HEAD`, `git verify-commit HEAD`. Name the golangci-lint version and the exact install command you used.
