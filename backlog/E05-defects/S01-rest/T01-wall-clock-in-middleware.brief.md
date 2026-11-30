# Brief: E05/S01/T01 Middleware reads the wall clock directly

## Must

1. `rest.Dependencies` gains a field `Now func() time.Time`. `app.Build` sets it to `time.Now`; that is the only place in the project that names `time.Now` for the REST layer.
2. `logRequest` takes the clock as a parameter and measures `duration_ms` with it. No function in `server/rest` calls `time.Now` or `time.Since` directly (`rg -n "time\.(Now|Since)" server` prints nothing).
3. A `GET /healthz` request still writes its log line with `duration_ms`, shown by the request and the log line.
4. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The direct call is at `server/rest/middleware.go:74` and `:81`. Change map: Responsibility `server/rest` middleware; Dependency none added; Seam the request log of any route; Reuse `rest.Dependencies` in `server/rest/routes.go`. No tests.

## Report

Each Must by number with the command and output; the commit hash.
