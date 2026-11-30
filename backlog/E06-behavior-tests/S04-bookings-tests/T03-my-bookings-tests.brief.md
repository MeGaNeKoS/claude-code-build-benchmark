# Brief: E06/S04/T03 My bookings tests

## Must

1. Each test below is in `tests/bookings/`, in `mybookings_positive_test.go` and `mybookings_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/bookings/...` and in one `go test -race ./tests/bookings/...` run before the report.

### Tests

2. Own confirmed bookings in slot order.
   Test: A books tuesday 11:00, then tuesday 09:00 in another room, then wednesday 10:00, then cancels wednesday; B books tuesday 09:00. A's `GET /me/bookings` is 200 with exactly tuesday 09:00 then 11:00, each in the `POST /bookings` body shape with the values it was created with; B's lists only its own; a member with none gets `{"bookings": []}`.
   Missing: without the account filter A sees B's booking; without the status filter the cancelled one appears; ordering by id puts 11:00 first.
3. In progress and ended.
   Test: A holds tuesday 09:00 and 10:00; with the clock at tuesday 09:30, both are listed; at 09:59:59 both; at exactly 10:00 only the 10:00 one; at 11:00 none.
   Missing: filtering on slot start instead of slot end drops 09:00 at 09:30; an inclusive end keeps it at 10:00.
4. Deleted room.
   Test: A books room `R` tuesday 09:00; with the clock at tuesday 09:30 (slot in progress, which does not block a delete) the admin deletes `R` (204); A's list still holds that booking with `room_name` `R`.
   Missing: joining only active rooms drops the booking.
5. No token is 401; `POST /me/bookings` is 405 with `Allow: GET, HEAD`.
   Missing: without the check, 200.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S04-bookings-tests/T03-my-bookings-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
