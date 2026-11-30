# Brief: E06/S02/T04 Admin account tests

## Must

1. Each test below is in `tests/accounts/`, in `admin_positive_test.go` and `admin_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/accounts/...` and in one `go test -race ./tests/accounts/...` run before the report.

### Tests

2. Admin created and recognized.
   Test: on a fresh program, the configured admin email and password sign in (201), and with that token `POST /rooms` with a valid room is 201.
   Missing: without the startup step the sign in is 401; without the admin flag the room request is 403.
3. Others are not the admin.
   Test: a signed up account's `POST /rooms` with the same body is 403 `forbidden`, and an account whose email differs from the admin's only by a `+tag` is also 403.
   Missing: without the admin check both are 201.
4. Existing admin password kept.
   Test: a second program on the same database file (first closed), configured with a different valid admin password: the first password signs in (201), the new one is 401 `invalid_credentials`.
   Missing: overwriting the password at startup swaps the two answers.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S02-accounts-tests/T04-admin-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. The invalid admin password at startup is already held by `tests/service`; do not repeat it. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
