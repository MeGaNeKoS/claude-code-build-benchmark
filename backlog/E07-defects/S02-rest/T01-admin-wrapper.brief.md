# Brief: E07/S02/T01 One admin route wrapper

## Must

1. `server/rest/auth.go` holds `adminOnly(directory *accounts.Service, next http.Handler) http.Handler`, returning `requireCaller(directory, requireAdmin(next))`. `registerRoomRoutes` (`rooms.go`) and `registerExportRoutes` (`export.go`) call it and define no `admin` closure of their own.
   Test: `rg -n "admin :=" server/rest` finds nothing.
2. Behavior is unchanged: `TestRoomRoutesRefuseMembersAndAnonymousCallers` and `TestExportRefusesMembersAndAnonymousCallers` pass with no edit to either test.
3. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./server/rest/...` pass, each run in the foreground with the Bash timeout at 600000 ms. Commit as one signed commit, `refactor(rest): ...`, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. Only `server/rest/auth.go`, `rooms.go`, and `export.go` change. The `signedIn` closures in the register functions are outside this task.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
