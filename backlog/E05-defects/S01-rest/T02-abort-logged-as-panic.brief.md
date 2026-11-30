# Brief: E05/S01/T02 A deliberate stream abort is logged as a handler panic

## Must

1. In `recoverPanic` (`server/rest/middleware.go`), a recovered value that is `http.ErrAbortHandler` is panicked again with `http.ErrAbortHandler` and not logged as "handler panicked". Shown with the export stream failure from E04/S01/T01 (a scratch build in the ignored `bin/scratch` folder, deleted afterwards): the log holds the export's own cause line and no "handler panicked" line, and curl reports an incomplete transfer.
2. Any other panic still logs "handler panicked" with the request id, value and stack, and answers 500 `internal_error` problem+json when no header was written: shown with a scratch handler or injected panic in the same scratch build.
3. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E05-defects/S01-rest/T02-abort-logged-as-panic.md`. No tests: the user asked for none. Change only `recoverPanic`; the export keeps its own cause log. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number with the log lines and the curl output. The commit hash.
