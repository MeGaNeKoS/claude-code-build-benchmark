# Brief: E07/S01/T01 Opening hours through encoding/json

## Must

1. `encodeHours(hours booking.OpeningHours) (string, error)` returns a JSON object built with `encoding/json`, keyed by the weekday number as a decimal string, each value `{"open":<int>,"close":<int>}`; closed days are absent; no hours encode as `{}`.
   Test: Monday 8 to 18 and Saturday 0 to 24 encode to a text that `encoding/json` unmarshals into `map[string]struct{Open, Close int}` with exactly keys `"1"` and `"6"` and those values.
   Missing: the current `1:8-18;6:0-24` text fails to unmarshal.
2. `decodeHours(text string) (booking.OpeningHours, error)` reads that format with `encoding/json` and returns an error for malformed JSON, a key that is not a whole number from 0 to 6, and an open or close outside 0 to 24.
   Test: rows in the negative hours file: `not json`, `{"7":{"open":8,"close":18}}`, `{"x":{"open":8,"close":18}}`, `{"1":{"open":-1,"close":18}}`, `{"1":{"open":8,"close":25}}`; each returns a non-nil error.
   Missing: the current decoder errors on all of them too, so each row must be seen failing against a decoder placeholder that returns nil error.
3. Encode then decode returns equal hours for: no days open, one day, all seven days, Sunday 0 to 24. The existing room round trip tests in `rooms_positive_test.go` still pass.
   Test: rows in the positive hours file.
4. `hoursEntrySeparator`, `hoursEntryFormat`, and the `fmt.Sscanf` parsing are gone from `hours.go`.
5. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./repositories/booking/...` pass. Commit as one signed commit, Conventional Commits subject (`fix(booking): ...`), staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. Only `repositories/booking/hours.go` and its two test files change. The stored column stays text; the rooms migration is unchanged.

Reuse: `booking.OpeningHours`, `booking.DayHours`, `booking.Hour`, `booking.FirstHour`, `booking.LastHour` (`services/booking`); `hourInRange` (`repositories/booking/hours.go`); `encoding/json`, `strconv.Atoi` for the key.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
