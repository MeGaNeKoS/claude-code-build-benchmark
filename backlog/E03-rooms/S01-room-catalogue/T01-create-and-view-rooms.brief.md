# Brief: E03/S01/T01 Create and view rooms

Read `ARCHITECTURE.md` first (its Rooms and API defaults). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `POST /v1/rooms` by the admin with `{"name", "capacity", "opening_hours"}` answers 201 with `{"id", "name", "capacity", "opening_hours"}`. `opening_hours` is an object with exactly the keys `monday` to `sunday`; each value is `{"open": <hour>, "close": <hour>}` or `null` for closed. The name is stored trimmed.
   Test: `tests/rooms/rooms_positive_test.go`, the admin creates a room with two closed days, observing 201 and the body echoing every day. Missing: 404.
2. `GET /v1/rooms` answers `{"rooms": [...]}` with every live room ordered by name ignoring case, and `GET /v1/rooms/{roomID}` answers one room, for any signed in person; without a token both answer 401.
   Test: positive file, the admin creates `b room` and `A room`, a member lists (observing `A room` first) and gets one by id; negative file, both routes without a token. Missing: 404.
3. `POST /v1/rooms` by a member answers 403 `admin_only`, and no room is created.
   Test: `tests/rooms/rooms_negative_test.go`, then the list is empty. Missing: 201.
4. Refused with 422 `validation_failed`, the `errors` array naming the field (`name`, `capacity`, or `opening_hours.<day>`): a name empty after trimming; a name over 100 characters (Unicode characters; exactly 100 is accepted); a capacity of 0, of 501, or not an integer; a weekday key missing; an `open` below 0 or above 23; a `close` below 1 or above 24; an `open` not before its `close`; a day object missing `open` or missing `close` (field `opening_hours.<day>`; a missing key is never read as hour 0). Several bad fields give one entry each, whichever layer finds them: a body with an empty name, capacity `"abc"`, `monday` missing, and `tuesday` as `{"close":18}` answers one 422 with exactly four entries, `name`, `capacity`, `opening_hours.monday`, `opening_hours.tuesday`.
   Test: negative file, one table, a row per case, plus the four entry row; positive file, rows for capacity 1 and 500, a 100 character name, `open` 0 with `close` 24, and `open` 23 with `close` 24. Missing: every negative row answers 201; the four entry row answers one or two entries; `{"close":18}` answers 201.
5. Refused with 400 `request_invalid`: an unknown top level field, an unknown weekday key (`funday`), an unknown key inside a day (`{"open":8,"close":18,"lunch":1}`), and the T01 malformed body cases.
   Test: negative file, a row per case. Missing: 201 for the unknown keys.
6. Refused with 409 `room_name_taken`: a name equal to a live room's name ignoring case and surrounding spaces (`" a ROOM "` against `A room`).
   Test: negative file. Missing: 201.
7. `GET /v1/rooms/{roomID}` for an id that does not exist, or is not a positive integer (`abc`, `0`, `-1`), answers 404 `room_not_found`.
   Test: negative file, one table. Missing: 400 or 500.
8. The opening hours rule is a table test beside its code covering every boundary of Must 4.
   Test: `services/booking/hours_test.go`.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.
10. The behavior suites run their tests in parallel: every test and subtest under `tests/` calls `t.Parallel()`, except one that sets process wide state (`t.Setenv`, a shared port) and the timing tests (`TestSignInTakesAsLongForAnUnknownEmailAsForAWrongPassword`, `TestSignInRefusesThrottledAttemptsFasterThanAWrongPasswordCosts`), which compare wall times and must not share the CPU; Go runs non parallel tests before the parallel ones start, so those keep the machine to themselves. Each test already builds its own program on its own file, so they share nothing. Every PBKDF2 hash costs about a second under `-race`, and each program hashes the admin password at startup, so `tests/accounts` takes 240 s run one test at a time.
   Test: the whole `go test -race ./...` run passes, run three times; report the wall time of `tests/accounts` before and after.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/booking/` (new package `booking`; later tasks add bookings and the waitlist here): `room.go` (`RoomID`, `Room`, `RoomInput`, name and capacity rules), `hours.go` (`DayHours`, `WeeklyHours`, their rule), `errors.go` (`ValidationError`, `FieldError`, `ErrAdminOnly`, `ErrRoomNotFound`, `ErrRoomNameTaken`), `service.go` (`Service`, `NewService`, the `Store` interface), `rooms.go` (`CreateRoom`, `ListRooms`, `GetRoom`).
- `repositories/booking/` (new package, imported as `bookingrepo`): `rooms.go`.
- `migrations/00005_rooms.sql` (number it after the last migration in the tree), with a down step.
- `server/rest/rooms.go`: the three routes, request and response shapes, the opening hours JSON conversion. `server/rest/problems.go`: `adminOnly` 403, `roomNotFound` 404, `roomNameTaken` 409, and the mapping of `booking.ValidationError` to `validationFailed`.
- `app/app.go`: builds the booking store and service, passes the service to `rest`.

Dependency: rest -> booking; booking -> accounts (for `accounts.Caller`, `accounts.RoleAdmin`); booking store -> booking; app -> booking, booking store. `booking` imports no store, no `database/sql`, no `net/http`.

Boundary: JSON `opening_hours` object -> `booking.WeeklyHours` (rest decodes the shape and the exact key set; booking checks the hour rules). Rows of `rooms` and `room_hours` -> `booking.Room` (store). Booking errors -> problems (rest).

Seam: the three routes through `testapp.New`, signed in through the account routes; the hours rule beside its code.

Reuse: `signedIn`, `decodeJSON`, `writeJSON`, `writeProblem`, `toProblem`, `fieldError`, `validationFailed`, `requestInvalid`, `accounts.Caller`, `accounts.RoleAdmin`, the harness's admin credentials and sign in helpers (add a helper for "a signed in admin client" and "a signed in member client" to `tests/testapp` if absent). Library: `strings.TrimSpace`, `strings.ToLower`, `utf8.RuneCountInString`, `strconv.ParseInt` for the path id, `http.Request.PathValue`.

### Schema

`rooms`: `id INTEGER PRIMARY KEY`, `name TEXT NOT NULL`, `name_key TEXT NOT NULL` (the trimmed name lowercased by `strings.ToLower`), `capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 500)`, `created_at INTEGER NOT NULL`, `deleted_at INTEGER` (null while live). Unique partial index on `name_key` where `deleted_at IS NULL`.
`room_hours`: `room_id INTEGER NOT NULL REFERENCES rooms(id)`, `weekday INTEGER NOT NULL CHECK (weekday BETWEEN 0 AND 6)` (Go's `time.Weekday`, Sunday 0), `open_hour INTEGER NOT NULL`, `close_hour INTEGER NOT NULL`, primary key `(room_id, weekday)`; a closed day has no row. Tens of rooms.

### Function plan

Top, create handler: `decodeJSON(r, &roomRequest)`; `toWeeklyHours(req.OpeningHours)` (shape errors are `requestInvalid` or `validationFailed` for a missing day); `booking.CreateRoom(ctx, caller, booking.RoomInput{...})`; map error or `writeJSON(201, toRoomResponse(room))`.

`services/booking`
- `type RoomID int64`; `type Room struct { ID RoomID; Name string; Capacity int; Hours WeeklyHours }`; `type RoomInput struct { Name string; Capacity int; Hours WeeklyHours }`.
- `type DayHours struct { Closed bool; Open, Close int }`; `type WeeklyHours [7]DayHours` indexed by `time.Weekday`.
- `const maxRoomNameRunes = 100`, `minCapacity = 1`, `maxCapacity = 500`, `firstOpenHour = 0`, `lastOpenHour = 23`, `firstCloseHour = 1`, `lastCloseHour = 24`.
- `func checkRoomInput(input RoomInput) (RoomInput, error)`: trims the name; collects one `FieldError` per bad field (fields `name`, `capacity`, `opening_hours.<lowercase English day>`) into a `*ValidationError`; returns the normalized input.
- `func checkWeeklyHours(hours WeeklyHours) []FieldError` and `func checkDayHours(day DayHours) error`.
- `func roomNameKey(name string) string`.
- `type Store interface { CreateRoom(ctx, NewRoom) (Room, error); ListLiveRooms(ctx) ([]Room, error); FindLiveRoom(ctx, RoomID) (Room, error) }` with `type NewRoom struct { Input RoomInput; NameKey string; CreatedAt time.Time }`; the store returns `ErrRoomNameTaken` on the unique index and `ErrRoomNotFound` when absent or deleted.
- `type Service struct` with store, clock, location; `func NewService(store Store, clock func() time.Time, location *time.Location) *Service`.
- `func requireAdmin(caller accounts.Caller) error`: `ErrAdminOnly` unless `caller.Role == accounts.RoleAdmin`.
- `func (s *Service) CreateRoom(ctx context.Context, caller accounts.Caller, input RoomInput) (Room, error)`: `requireAdmin`; `checkRoomInput`; `store.CreateRoom`.
- `func (s *Service) ListRooms(ctx context.Context) ([]Room, error)` and `func (s *Service) GetRoom(ctx context.Context, id RoomID) (Room, error)`.

`repositories/booking`
- `type Store struct { db *sql.DB }`; `func NewStore(db *sql.DB) *Store`.
- `CreateRoom`: inserts the room and its open days in one transaction; maps the unique violation to `booking.ErrRoomNameTaken` through `sqlite.IsUniqueViolation(err error) bool`, a function this task adds to `infrastructure/sqlite` (the edge store -> sqlite is in the architecture); move the accounts store's extended code 2067 check into it and call it from both stores.
- `ListLiveRooms`: rooms with `deleted_at IS NULL` ordered by `name_key, id`, with their hours.
- `FindLiveRoom`: one live room with its hours, or `booking.ErrRoomNotFound`.

`server/rest/rooms.go`
- `type roomRequest struct { Name string; Capacity json.Number or int; OpeningHours map[string]*dayHoursJSON }` with JSON names; a non integer capacity becomes a `capacity` field error (decide the decoding that gives that, and say which).
- `type dayHoursJSON struct { Open, Close *int }` decoded strictly (unknown keys refused); a nil `Open` or `Close` is a field error `opening_hours.<day>`.
- `func toWeeklyHours(days map[string]*dayHoursJSON) (booking.WeeklyHours, []booking.FieldError, error)`: unknown day key is the error (`requestInvalid`); missing day, or a day missing `open` or `close`, is a returned field error `opening_hours.<day>`; `null` is closed.
- Merging, in the create handler: when decoding gave field errors (capacity not an integer, from `toWeeklyHours`), call the exported pure rule `booking.CheckRoomInput(input RoomInput) error` (the renamed `checkRoomInput`; `CreateRoom` keeps calling it) on the input built from what did decode, drop its entries for fields decoding already reported, and answer one `validationFailed` with both sets, without calling `CreateRoom`. With no decoding errors, the handler calls `CreateRoom` as before.
- `func toRoomResponse(room booking.Room) roomResponse`.
- `func parseRoomID(r *http.Request) (booking.RoomID, error)`: not a positive integer is `booking.ErrRoomNotFound`.

Quoted from the user: "Admins create and edit rooms through the API."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A file over 1000 lines is full, tests included." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 9.
