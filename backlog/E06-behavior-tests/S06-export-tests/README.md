# S06 Export tests

As the maintainer, I can change the export and know at once if it leaks or drops a row, writes a wrong value, or lets a formula through.

## Acceptance criteria

- `go test -race ./tests/export/...` passes.
- Every criterion of E04/S01/T01 is held by a test that fails when that behavior is gone.
