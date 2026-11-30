# Brief: E04/S01/T01 Book a seat

Read `ARCHITECTURE.md` first (its Time, Bookings, and Database defaults). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `POST /v1/bookings` with `{"room_id": <int>, "start": <RFC 3339>}` by a signed in person answers 201 with `{"id", "room_id", "start", "end", "status": "confirmed", "created_at"}`; `start`, `end` (start plus one hour), and `created_at` are written by `formatInstant` in the configured zone.
   Test: `tests/bookings/book_positive_test.go`, a room open every day 08 to 18, a member books tomorrow 10:00 local, observing every field. Missing: 404.
2. The same instant written with a different offset books the same slot: `10:00+01:00` and `09:00Z` are one slot, so a second person's booking of it with the other spelling fills the same seat count (capacity 1 then answers `slot_full`).
   Test: negative file. Missing: 201.
3. Refusals, checked in this order, each with its status and code: a `start` that is not RFC 3339 or a missing `room_id`, 422 `validation_failed` naming the field; a start not on a local hour (minute, second, or fraction not zero in the configured zone), 422 `start_not_on_the_hour`; a missing or deleted room, 404 `room_not_found`; a start at or before now, 422 `slot_started`; a start later than now plus 720 hours, 422 `beyond_booking_window`; a slot whose local start hour is outside the room's hours for its local weekday, or on a closed weekday, 422 `outside_opening_hours`; a person already holding a confirmed booking for that slot start in any room, 409 `already_booked_this_hour`; a slot holding capacity confirmed bookings, 409 `slot_full`.
   Test: `tests/bookings/book_negative_test.go`, one table, a row per refusal, each row starting from a state where only that rule is broken. Positive file: a start exactly now plus 720 hours is accepted; a start at the room's last open hour (17:00 for 08 to 18) is accepted and 18:00 is refused (negative row). Missing: every negative row answers 201.
4. Without a token, 401.
   Test: negative file.
5. Capacity is never exceeded and one person never holds two bookings in one hour, under concurrent requests: capacity 2 and 7 different people booking one slot at once give exactly 2 answers 201 and 5 answers `slot_full`; one person booking the same hour in 5 rooms at once gets exactly one 201 and four `already_booked_this_hour`.
   Test: positive file (`TestConcurrentBookingsNeverOverfillASlot`, `TestConcurrentBookingsGiveOnePersonOneSeatPerHour`), all requests started together behind a barrier, then the day's count read back through the database file. Missing: without the immediate transaction around the checks and the insert, more than 2 succeed in some runs. Run each with `-count=20` and report it.
6. DST, with the program's zone `America/New_York`: on Sunday 2026-11-01 (fall back) `2026-11-01T01:00:00-04:00` and `2026-11-01T01:00:00-05:00` are two separate slots, both bookable by one person (two different hours), and each answers its own `start` and `end`; on Sunday 2026-03-08 (spring forward) a request for `2026-03-08T02:00:00-05:00` is the instant 03:00 EDT and books the 03:00 slot, answering `start` `2026-03-08T03:00:00-04:00`. Rooms open 00 to 24 on Sundays; the test clock is set less than 30 days before each date.
   Test: positive file. Missing: with the grid computed in UTC or with fixed offsets, the second fall back booking answers `already_booked_this_hour` or the starts are wrong.
7. The hour grid and the booking window are table tests beside their code: on the hour and not (minute, second, nanosecond), both fall back 01:00 instants, the spring forward 03:00, a zone with a 30 minute offset (`Asia/Kolkata`: 10:00 local is on the hour, 10:30 local is not); started at exactly now, one nanosecond after; window at exactly 720 hours and one second more; opening hours at open, close minus one, close, and a closed day.
   Test: `services/booking/slot_test.go`, `services/booking/bookable_test.go`.
8. A confirmed booking per person per slot start is also enforced by a partial unique index; the store maps its violation to `already_booked_this_hour`.
   Test: covered by Must 5's second test passing with the index; report the index.
9. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility:
- `services/booking/slot.go`: `Slot` and the hour grid in the configured zone. `services/booking/bookable.go`: the rule that a slot can be booked now in a room (started, window, opening hours). `services/booking/booking.go`: `BookingID`, `BookingStatus`, `Booking`, `NewBooking`. `services/booking/book.go`: `Book`. `services/booking/errors.go`: the new errors. `services/booking/service.go`: the `Store` and `Tx` interfaces grow.
- `repositories/booking/bookings.go`: booking queries; `repositories/booking/tx.go`: the transaction the service's atomic work runs in.
- `migrations/000NN_bookings.sql` (next number), with a down step.
- `server/rest/bookings.go`: the route, its shapes. `server/rest/problems.go`: the new codes and their mapping.

Dependency: no new edge.

Boundary: JSON `start` text -> `time.Time` (rest parses RFC 3339) -> `booking.Slot` (booking checks the grid). `slot_start` stored as Unix seconds UTC -> `Slot` (store). Booking errors -> problems (rest).

Seam: `POST /v1/bookings` through `testapp.New` (with `Options.Location` for Must 6 and the test clock); the grid and the bookable rule beside their code.

Reuse: `signedIn`, `decodeJSON`, `writeJSON`, `formatInstant`, `writeProblem`, `toProblem`, `validationFailed`, `booking.Service`, `FindLiveRoom`, `Room`, `WeeklyHours`, `DayHours`, `ErrRoomNotFound`, `ValidationError`, `FieldError`, `bookingrepo.Store`, `sqlite.IsUniqueViolation`, the harness's admin and member clients and clock. Library: `time.Parse(time.RFC3339, ...)`, `time.Time.In`, `time.Time.Truncate` is not the grid (it works in UTC; do not use it for the local hour).

### Schema

`bookings`: `id INTEGER PRIMARY KEY`, `room_id INTEGER NOT NULL REFERENCES rooms(id)`, `user_id INTEGER NOT NULL REFERENCES users(id)`, `slot_start INTEGER NOT NULL` (Unix seconds UTC), `status TEXT NOT NULL CHECK (status IN ('confirmed','cancelled'))`, `created_at INTEGER NOT NULL`, `cancelled_at INTEGER`. Index on `(room_id, slot_start)`. Partial unique index on `(user_id, slot_start)` where `status = 'confirmed'`. Hundreds of rows a day.

### Function plan

Top, `Service.Book(ctx, caller, roomID, start)`: `NewSlot(start, s.location)`; `s.store.Atomically(ctx, func(tx Tx) error { room := tx.FindLiveRoom; checkBookable(slot, room.Hours, s.clock(), s.location); held := tx.HoldsConfirmedAt(caller.ID, slot) -> ErrAlreadyBookedThisHour; taken := tx.CountConfirmed(room.ID, slot) -> ErrSlotFull when taken >= room.Capacity; booking = tx.InsertBooking(NewBooking{...}) })`; return the booking.

`services/booking`
- `type Slot struct { start time.Time }` (unexported field, UTC); `func NewSlot(start time.Time, location *time.Location) (Slot, error)`: `ErrStartNotOnTheHour` unless the local minute, second, and nanosecond are zero; `func (s Slot) Start() time.Time`; `func (s Slot) End() time.Time` (start plus `slotLength = time.Hour`); `func SlotAt(unixSeconds int64) Slot` for the store.
- `const bookingWindow = 720 * time.Hour`.
- `func checkBookable(slot Slot, hours WeeklyHours, now time.Time, location *time.Location) error`: `ErrSlotStarted` when start is not after now; `ErrBeyondBookingWindow` when start is after now plus `bookingWindow`; `ErrOutsideOpeningHours` unless `insideOpeningHours`.
- `func insideOpeningHours(slot Slot, hours WeeklyHours, location *time.Location) bool`: the local weekday's day is open and `Open <= local hour < Close`.
- `type BookingID int64`; `type BookingStatus string` with `StatusConfirmed`, `StatusCancelled`; `type Booking struct { ID BookingID; RoomID RoomID; UserID accounts.UserID; Slot Slot; Status BookingStatus; CreatedAt time.Time; CancelledAt time.Time }` (zero `CancelledAt` unless cancelled); `type NewBooking struct { RoomID; UserID; Slot; CreatedAt }`.
- Errors: `ErrStartNotOnTheHour`, `ErrSlotStarted`, `ErrBeyondBookingWindow`, `ErrOutsideOpeningHours`, `ErrSlotFull`, `ErrAlreadyBookedThisHour`.
- `Store` gains `Atomically(ctx context.Context, work func(Tx) error) error`; `type Tx interface { FindLiveRoom(ctx, RoomID) (Room, error); HoldsConfirmedAt(ctx, accounts.UserID, Slot) (bool, error); CountConfirmed(ctx, RoomID, Slot) (int, error); InsertBooking(ctx, NewBooking) (Booking, error) }`.
- `func (s *Service) Book(ctx context.Context, caller accounts.Caller, roomID RoomID, start time.Time) (Booking, error)`.

`repositories/booking`
- `func (s *Store) Atomically(ctx, work)`: begins one transaction (immediate, from the connection settings), runs `work` with a `Tx` over it, commits on nil, rolls back on every other exit including a panic in `work`.
- The four `Tx` methods, one statement each; `InsertBooking` maps the partial unique index violation to `booking.ErrAlreadyBookedThisHour`.

`server/rest/bookings.go`
- `type bookingRequest struct { RoomID int64; Start string }` with JSON names `room_id`, `start`; missing or non positive `room_id` and an unparsable `start` are field errors.
- `func toBookingResponse(b booking.Booking, location *time.Location) bookingResponse`.
- `toProblem`: `startNotOnTheHour`, `slotStarted`, `beyondBookingWindow`, `outsideOpeningHours` as 422; `slotFull`, `alreadyBookedThisHour` as 409.

Quoted from the user: "A one hour grid, on the hour. A booking is one slot. At most 30 days ahead, and never a slot that has already started." and "a person can't hold two bookings for the same hour, in any room" and "Handle DST days correctly."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A file over 1000 lines is full, tests included." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code; the `-count=20` results for Must 5; the index for Must 8. List the files created or changed. Give the final output of the commands in Must 9.
