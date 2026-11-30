# Brief: E07/S01/T01 Sign in timing test flaky under load

Read the defect ticket beside this file. Load the `coding-practices` skill and work from its coder card. A test change only; no product code changes.

## Must

1. `TestSignInTakesAsLongForAnUnknownEmailAsForAWrongPassword` (`tests/accounts/sign_in_negative_test.go`) compares the fastest of several samples per path instead of one sample each: it alternates wrong password and unknown email sign ins, at least three of each, and fails when the fastest unknown email sample is under half the fastest wrong password sample. The sample count is a named constant beside the test. No sample may be refused by the sign in throttle (5 failures per email in 15 minutes): stay under it per email, or spread the wrong password samples over several registered accounts.
   Test: the test itself.
   Missing: with the unknown email path made to skip the dummy hash (a temporary local edit, reverted, not committed), the test fails; report that run's output.
2. The full `go test -race -count=1 ./...` passes five consecutive times; report each run's `tests/accounts` line.
3. `TestSignInRefusesThrottledAttemptsFasterThanAWrongPasswordCosts`, the other timing test, gets the same fastest of several treatment if its comparison takes one sample per side; report which it was.
4. `go build ./...`, `go vet ./...`, and `bin/golangci-lint run ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Scope: `tests/accounts` only. Do not edit `backlog/` or `ARCHITECTURE.md`. The day view task's changes are uncommitted in the tree and stay as they are; do not commit until the lead accepts.

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Answer each Must by number with the commands' output. List the files changed.
