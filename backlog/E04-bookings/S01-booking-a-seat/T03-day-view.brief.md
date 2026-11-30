# Brief: E04/S01/T03 Day view

Read `ARCHITECTURE.md` first (its Time default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `GET /v1/rooms/{roomID}/days/{date}` with `date` as `YYYY-MM-DD` answers 200 `{"room_id", "date", "slots": [...]}`: one entry per slot of that local date inside the room's hours for that weekday, in time order, each `{"start", "end", "capacity", "taken"}`, `taken` counting confirmed bookings only, instants through `formatInstant`.
   Test: `tests/bookings/day_view_positive_test.go`, a room open 08 to 12 with capacity 3, two bookings at 09:00 and one at 11:00 plus one booking cancelled through the database file at 10:00, observing four slots with taken 0, 2, 0, 1. Missing: 404.
2. For the admin each slot also has `"booked_by": [<email>, ...]` (sorted, confirmed only); for a member the key is absent.
   Test: positive file, the same day asked by the admin and by a member. Missing: the admin response has no emails.
3. A weekday the room is closed answers `"slots": []`. A date in the past or more than 30 days ahead is answered the same way as any other.
   Test: positive file, a closed Sunday, a date a year back, and a date 60 days ahead. Missing: 404 or 422 for those dates.
4. DST, with the program's zone `America/New_York` and a room open 00 to 24 on Sundays: 2026-03-08 answers 23 slots and none starts at local 02:00; 2026-11-01 answers 25 slots, two of them with local start 01:00 and different instants, each with its own `taken` (book one of them in the test and see 1 and 0).
   Test: positive file. Missing: with slots built by `time.Date` per local hour, the spring day repeats 03:00 and the fall day has 24 slots.
5. Refused: a date that is not a calendar date (`2026-02-30`, `2026-13-01`, `20260101`, `today`), 422 `validation_failed` naming `date`; a missing, deleted (set `deleted_at` in the database file), or non numeric room, 404 `room_not_found`; no token, 401.
   Test: `tests/bookings/day_view_negative_test.go`, one table. Missing: 200 or 500.
6. The day's slot list is a table test beside its code: an ordinary day, a closed day, open 0 to 24, the two DST days, and a zone with a 30 minute offset (`Asia/Kolkata`).
   Test: `services/booking/day_slots_test.go`.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/day_slots.go`: the slots of a local date. `services/booking/day_view.go`: `DayView`, the admin only emails. `services/booking/service.go`: `EmailDirectory`. `repositories/booking/bookings.go`: bookers per slot for a room and a time range. `services/accounts/` and `repositories/accounts/users.go`: `EmailsOf`. `server/rest/day_view.go`: the route, the date parsing, the response.

Dependency: no new edge. As `ARCHITECTURE.md` says, `booking` declares the email lookup it needs, `type EmailDirectory interface { EmailsOf(ctx context.Context, ids []accounts.UserID) (map[accounts.UserID]accounts.Email, error) }`, and `app` hands it the accounts service, which gains `EmailsOf` over a new accounts store query. The booking store never reads the `users` table.

Boundary: path `date` text -> `booking.LocalDate` (rest parses with `time.Parse("2006-01-02", ...)` and checks it round trips, so `2026-02-30` is refused) -> slots (booking).

Seam: the route through `testapp.New`; the slot list beside its code.

Reuse: `Slot`, `NewSlot`, `insideOpeningHours`, `WeeklyHours`, `FindLiveRoom`, `ErrRoomNotFound`, `requireAdmin` or the role check, `parseRoomID`, `formatInstant`, `signedIn`, `writeJSON`, the harness.

### Function plan

Top, `Service.DayView(ctx, caller, roomID, date)`: `FindLiveRoom`; `daySlots(date, room.Hours, s.location)`; `store.SlotOccupancy(ctx, room.ID, from, to)`; when `caller.Role == accounts.RoleAdmin`, `s.emails.EmailsOf(ctx, every booker id)`; merge into `[]DaySlot`.

`services/booking`
- `type LocalDate struct { Year int; Month time.Month; Day int }`.
- `func daySlots(date LocalDate, hours WeeklyHours, location *time.Location) []Slot`: from the instant of local midnight of `date` to local midnight of the next date, step one hour in absolute time, keep each instant whose local minute is zero, whose local date is `date`, and that `insideOpeningHours`. (Local midnight can itself not exist in some zones; start from `time.Date(..., 0, 0, 0, 0, location)` and step back to the first instant of the date if needed; say how you handled it.)
- `type DaySlot struct { Slot Slot; Capacity, Taken int; BookedBy []string }`; `type DayView struct { RoomID RoomID; Date LocalDate; Slots []DaySlot }`.
- `Store` gains `SlotOccupancy(ctx, RoomID, from, to time.Time) (map[int64][]accounts.UserID, error)` keyed by slot start Unix seconds, the user ids of confirmed bookings.
- `NewService` takes one named structure, `func NewService(deps Dependencies) *Service` with `type Dependencies struct { Store Store; Clock func() time.Time; Location *time.Location; Emails EmailDirectory }`, replacing its positional parameters; `app` fills it, passing the accounts service as `Emails`. `accounts.Service.EmailsOf` calls a new `accountsrepo.Store.EmailsOf` (one query with the ids bound as parameters, built with placeholders, never joined into the SQL text).
- `func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date LocalDate) (DayView, error)`: `BookedBy` sorted, filled only for the admin.

rest: `GET /v1/rooms/{roomID}/days/{date}` under `signedIn`; `booked_by` written only when the caller is admin.

Quoted from the user: "Anyone signed in sees how many seats are taken in each slot, in any room. Admins also see who booked." and "The day view and the CSV use it. Handle DST days correctly."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 7.
