# Brief: E06/S03/T01 Create and read room tests

## Must

1. Each test below is in `tests/rooms/`, in `create_positive_test.go` and `create_negative_test.go` (the list, Musts 7 and 8, may have its own pair `list_positive_test.go` and `list_negative_test.go`), built on `tests/harness`, and passes in `go test ./tests/rooms/...` and in one `go test -race ./tests/rooms/...` run before the report. Cases differing only in input and expected result are rows of one test. Add room helpers (create a room, an always open room) to `tests/harness` for later tasks.

### Tests

2. Room created and read back.
   Test: the admin's `POST /rooms` with `{"name":"Hall","capacity":5,"opening_hours":{"monday":{"open":8,"close":20}}}` is 201 with a positive `id`, the name, the capacity, monday 8 to 20 and every other weekday `null`; `GET /rooms/{id}` by a member returns the same body.
   Missing: without storing hours the read back has every weekday `null`; without a missing weekday reading as closed it is absent or zero.
3. Accepted bounds, rows: name of 1 and of 100 characters, capacity 1 and 500, hours `{"open":0,"close":24}` and `{"open":23,"close":24}` are each 201. A name sent as `"  Hall  "` is stored and read back as `Hall`.
   Missing: an off by one bound refuses a row; without trimming the name reads back with its spaces.
4. Field refusals, rows, each 400 `invalid_field` with `errors[0].field` naming the field: name empty, name of only spaces and of 101 characters (`name`); capacity 0 and 501 (`capacity`); weekday key `funday` with hours, and `"funday": null` (`opening_hours.funday`); a key of 10 characters, `"wednesdays"` (`opening_hours`); hour 25; open equal to close; open after close (`opening_hours.monday`).
   Missing: without the check a row is 201.
5. Not admin, rows: a member with a valid body is 403 `forbidden`; no token is 401.
   Missing: without the admin check the member row is 201.
6. Name taken.
   Test: with `Hall` existing, `hall`, `HALL` and `" Hall "` are 409 `room_name_taken`; after `Hall` is deleted, a new `Hall` is 201.
   Missing: a case sensitive check makes them 201; a unique index not limited to active rooms refuses the last row.
7. List.
   Test: rooms `beta`, `Alpha`, `gamma` created; `GET /rooms` lists them as `Alpha`, `beta`, `gamma`. After `gamma` is deleted with `DELETE /rooms/{id}`, the list holds `Alpha`, `beta`, and `GET /rooms/{id}` of `gamma` is 404 `room_not_found`.
   Missing: without ordering by name key the order is by id; without the state filter `gamma` stays listed and readable.
8. Unknown room, rows: `GET /rooms/999`, `/rooms/0`, `/rooms/abc` are 404 `room_not_found`; `GET /rooms` and `GET /rooms/{id}` with no token are 401.
   Missing: without the lookup check the request is 200 or 500.
9. Body shape, rows, each 400 `invalid_request`: `name` missing; `capacity` missing; monday given without `close`; capacity `2.5`; an unknown field. A member sending capacity 0 is 400 `invalid_field` with field `capacity`, not 403.
   Missing: without strict parsing these reach 201 or `invalid_field`; checking the admin first makes the member row 403.
10. Race.
    Test: the admin sends two creates of the same name at once, for 10 rounds with a new name each round: each round gives one 201 and one 409 `room_name_taken`, and `GET /rooms` holds that name once.
    Missing: a check outside the unique index lets both through and lists the name twice; an unmapped index error makes the loser a 500.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S03-rooms-tests/T01-create-and-read-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`; the product rules are in `backlog/E03-scheduling/S01-rooms/T01-create-and-read-rooms.brief.md` (Musts 5 to 7). Musts 2 to 8 are already in commit `0d2046b`; this rewrite adds rows to Musts 3, 4, 6, 7 and 8 and adds Musts 9 and 10. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
