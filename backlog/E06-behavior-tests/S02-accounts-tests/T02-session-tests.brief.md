# Brief: E06/S02/T02 Session tests

## Must

1. Each test below is in `tests/accounts/`, in `session_positive_test.go` and `session_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/accounts/...` and in one `go test -race ./tests/accounts/...` run before the report. Cases differing only in input and expected result are rows of one test.

### Tests

2. Sign in.
   Test: with the stand-in clock at T, `POST /sessions` with a signed up account's email (in another letter case) and password is 201 with a 43 character `token` and `expires_at` equal to T plus 24 hours in RFC 3339 in Europe/Berlin; `GET /me/bookings` with that token is 200.
   Missing: without the session the protected request is 401; a wrong lifetime gives another `expires_at`.
3. Only the token's hash is stored.
   Test: the `sessions` table holds one row whose `token_hash` is the lowercase hex SHA-256 of the token, and no column of any row equals the token.
   Missing: storing the token puts it in the row.
4. Same refusal for wrong password and unknown email, rows: a wrong password for an existing account and an email with no account are both 401 `invalid_credentials`, with equal `title`, `detail` and `errors`.
   Missing: distinguishing them gives different codes or details.
5. Sign out.
   Test: `DELETE /sessions/current` with the token is 204; the same token on `GET /me/bookings` and on a second `DELETE /sessions/current` is 401 `unauthenticated`; another session of the same account still works.
   Missing: without deleting the session the token stays 200; deleting by account ends the other session too.
6. Expiry.
   Test: with the clock advanced to the token's expiry minus one second, `GET /me/bookings` is 200; advanced to exactly the expiry, it is 401 `unauthenticated`.
   Missing: without the expiry check the second request is 200; checking `now > expires_at` instead makes it 200 too.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S02-accounts-tests/T02-session-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output. The unauthenticated header cases are already held by `tests/service`; do not repeat them.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
