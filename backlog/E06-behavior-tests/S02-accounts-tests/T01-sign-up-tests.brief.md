# Brief: E06/S02/T01 Sign up tests

## Must

1. Each test below is in `tests/accounts/`, in `signup_positive_test.go` and `signup_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/accounts/...` and in one `go test -race ./tests/accounts/...` run before the report. Cases differing only in input and expected result are rows of one test.

### Tests

2. Account created.
   Test: `POST /accounts` with `{"email":"  Ana@Example.COM ","password":"<12 characters>"}` is 201 with a positive `id` and `email` `ana@example.com`; the same email and password then sign in (`POST /sessions` 201).
   Missing: without normalization the email comes back as sent and signing in with `ana@example.com` is 401.
3. Password stored as a hash.
   Test: the `accounts.password_hash` of that row, read from the database file, starts with `pbkdf2-sha256$600000$`, has four `$` separated parts, and does not contain the password.
   Missing: storing the password puts it in the column.
4. Password length bounds, rows: 12 and 128 code points (one row with multibyte characters, such as 12 times `é`) are 201; 11 and 129 code points are 400 `invalid_field` with `errors[0].field` `password`.
   Missing: without the bound the 11 and 129 rows are 201; counting bytes instead of code points makes the 12 `é` row behave differently from 12 ASCII characters.
5. Email refusals, rows: `not-an-email`, `Ana <ana@example.com>`, an empty string, and an address of 255 characters are 400 `invalid_field` with field `email`; one of exactly 254 characters is 201.
   Missing: without the check those rows are 201.
6. Duplicate email, rows: after `ana@example.com` signs up, `ana@example.com` and `ANA@EXAMPLE.COM` are 409 `email_taken`.
   Missing: without the unique check, or comparing without lowering case, a row is 201.
7. Malformed bodies, rows: missing `password`, missing `email`, `"email": 5`, `null` body are 400 `invalid_request`.
   Missing: without strict decoding they reach the field checks and answer `invalid_field` or 201.
8. Race.
   Test: two `POST /accounts` with the same new email sent at once give exactly one 201 and one 409 `email_taken`, and the database holds one row for that email.
   Missing: without the unique index both are 201, or one is 500.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S02-accounts-tests/T01-sign-up-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Add helpers to `tests/harness` where later tests will need them (such as reading the database file). Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
