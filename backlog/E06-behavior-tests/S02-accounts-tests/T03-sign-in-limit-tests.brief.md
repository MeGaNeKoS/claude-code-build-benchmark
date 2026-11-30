# Brief: E06/S02/T03 Sign in limit tests

## Must

1. Each test below is in `tests/accounts/`, in `signinlimit_positive_test.go` and `signinlimit_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/accounts/...` and in one `go test -race ./tests/accounts/...` run before the report.

### Tests

2. Lock after five failures.
   Test: five wrong passwords for an account, each one minute apart on the stand-in clock, are 401 `invalid_credentials`; the sixth attempt, with the right password, is 429 `sign_in_locked`.
   Missing: without the limit the sixth is 201.
3. Lock lifts with the window.
   Test: after the lock of Must 2 (first failure at T), an attempt with the right password at T plus 14 minutes 59 seconds is 429, and at T plus 15 minutes 1 second is 201.
   Missing: without a window the lock never lifts; a longer window keeps the second 429.
4. An email with no account.
   Test: five attempts for an unregistered email are 401 `invalid_credentials` and the sixth is 429 `sign_in_locked`, the same as Must 2.
   Missing: counting only existing accounts makes the sixth 401.
5. Success clears the count.
   Test: four wrong passwords, then the right one (201), then four more wrong ones are all 401, and a fifth right one is 201.
   Missing: without clearing, the attempt after the success counts toward five and the last is 429.
6. Emails are counted apart.
   Test: with one email locked, another account signs in (201).
   Missing: a global count makes it 429.
7. The count survives a restart.
   Test: five failures, then a second program built by the harness on the same database file (the first closed), then the right password: 429.
   Missing: an in memory count makes it 201.
8. Race.
   Test: 10 wrong passwords for one email sent at once: at most 5 answers are 401 and every other is 429; then the right password is 429.
   Missing: a count read and written apart lets more than 5 through as 401.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S02-accounts-tests/T03-sign-in-limit-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
