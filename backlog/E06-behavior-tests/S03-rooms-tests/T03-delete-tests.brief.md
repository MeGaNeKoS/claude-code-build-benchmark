# Brief: E06/S03/T03 Delete room tests

## Must

1. Each test below is in `tests/rooms/`, in `delete_positive_test.go` and `delete_negative_test.go`, built on `tests/harness`, and passes in `go test ./tests/rooms/...` and in one `go test -race ./tests/rooms/...` run before the report.

### Tests

2. Deleted room disappears.
   Test: the admin's `DELETE /rooms/{id}` on a room with no bookings is 204 with an empty body; then `GET /rooms` omits it and, rows, `GET /rooms/{id}`, `GET /rooms/{id}/days/<a date>`, `PUT /rooms/{id}`, `DELETE /rooms/{id}`, `POST /bookings` and `POST /waitlist` on it are 404 `room_not_found`.
   Missing: without the state change each row answers as for a live room.
3. Future booking blocks.
   Test: with a confirmed booking at a future slot, delete is 409 `room_has_future_bookings` and `GET /rooms/{id}` is 200 unchanged; after the owner cancels it, delete is 204.
   Missing: without the check the first delete is 204.
4. Bookings that do not block, rows: a booking whose slot is in progress (clock set inside it) and a booking whose slot has ended do not block (204).
   Missing: counting started slots makes the in progress row 409.
5. Name reused.
   Test: after deleting `Hall`, creating `HALL` is 201 with a new id.
   Missing: a unique index over deleted rooms makes it 409.
6. Not admin, rows: a member is 403, no token 401; a member on a deleted room is 403, not 404.
   Missing: without the admin check the member row is 204.
6a. Unknown ids, rows: the admin's delete of ids 999, 0, `-1` and `abc` is 404 `room_not_found`; `PATCH /rooms/{id}` is 405 with `Allow: GET, HEAD, PUT, DELETE`.
   Missing: without the lookup a row is 204 or 500.
7. Race.
   Test: 10 rounds, each on a fresh room with a fresh member: `DELETE /rooms/{id}` and the member's `POST /bookings` for a future slot in it sent at once. Every round ends as either (delete 204, booking 404 `room_not_found`, no confirmed booking in that room) or (booking 201, delete 409, room still listed). Never both 204 and 201.
   Missing: a check and state change in separate transactions lets a round end with the room deleted and a confirmed future booking in it.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. The ticket is `backlog/E06-behavior-tests/S03-rooms-tests/T03-delete-tests.md`; how E06 tests are built is in `backlog/E06-behavior-tests/README.md`. Change no product code; a test that fails because the product is wrong is a defect: report it with its output.

Builds, lint and tests run in the foreground. Never run a docker command. From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

## Report

Each Must by number: the test name, the `go test` output of both runs with durations, and for each test what it would observe with the behavior absent, reasoned from the code. The commit hash of one signed commit following the `meganeko-ai-workflows:git-command` skill, no Co-Authored-By line, not pushed.
