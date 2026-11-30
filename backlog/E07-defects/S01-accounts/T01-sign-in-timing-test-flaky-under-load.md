---
status: done
owner: repo-implementer
depends_on: []
---

# Sign in timing test fails under full suite load

Failing case: during a full `go test -race -count=1 ./...` run, `TestSignInTakesAsLongForAnUnknownEmailAsForAWrongPassword` (`tests/accounts`) failed with an unknown email taking 3.7 s against 9.6 s for a wrong password, below the required half. It passed alone and on a package rerun. The lead reproduced it in a full run: unknown email 3.54 s, wrong password 7.71 s.

The exemption from `t.Parallel()` keeps the test alone only inside its package: `go test ./...` runs other packages' tests in other processes at the same time, so the two wall times share the CPU with them.

Done when:
- The test still fails when the unknown email path skips the dummy hash (the property it guards), and passes on every run of the full `go test -race ./...` suite, checked by five consecutive full runs.
