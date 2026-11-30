# Brief: E03/S02/T01 Book a slot

## Must

1. Migration `00005_bookings.sql` creates `bookings(id INTEGER PRIMARY KEY, room_id INTEGER NOT NULL REFERENCES rooms(id), account_id INTEGER NOT NULL REFERENCES accounts(id), slot_start INTEGER NOT NULL, status TEXT NOT NULL CHECK (status IN ('confirmed','cancelled')), created_at INTEGER NOT NULL, cancelled_at INTEGER, CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL)))`, an index on `(room_id, slot_start, status)`, and a unique index on `(account_id, slot_start)` where `status = 'confirmed'`; its down step drops them. `slot_start` is UTC unix seconds.
2. `POST /bookings` with `{"room_id": n, "slot_start": "<RFC 3339>"}` by a signed in account answers 201 with `{"id", "room_id", "room_name", "slot_start", "slot_end", "status": "confirmed", "created_at", "cancelled_at": null}`, every time in RFC 3339 in the system time zone, `slot_end` one hour after `slot_start`. Without a valid token: 401.
3. Refusals, checked in this order, each with its code: a start that is not on a local hour boundary in the system zone (minute, second and fraction zero there) 422 `slot_not_on_grid`; a start at or before now 422 `slot_started`; a start later than now plus 30 calendar days in the system zone 422 `slot_beyond_horizon`; a room that is unknown, deleted, or a `room_id` that is not positive 404 `room_not_found`; a local start hour outside that weekday's `[open, close)` 422 `outside_opening_hours`; the caller already holds a confirmed booking with the same `slot_start` in any room 409 `already_booked_that_hour`; the slot already holds capacity confirmed bookings 409 `slot_full`.
4. A `slot_start` that is not an RFC 3339 string is 400 `invalid_field` with field `slot_start`; a missing field, a non integer `room_id`, or an unknown field is 400 `invalid_request`.
5. The room lookup, the checks of opening hours, the person's hour, the seat count, and the insert run in one write transaction, so with capacity 1 and 10 concurrent requests from 10 accounts for one slot exactly one gets 201 and nine get `slot_full`, and with capacity 5 at most 5 rows are confirmed. The unique index stays as a backstop: if the insert still meets it, the answer is `already_booked_that_hour`.
6. DST, shown with a stand in clock in a scratch entry in an ignored folder (deleted afterwards), with `Europe/Berlin` and a room open 0 to 24 every day: on 2027-10-31 both `02:00+02:00` and `02:00+01:00` book as two separate slots with `slot_end` one hour after each; on 2027-03-28 `02:00+01:00` is the same instant as `03:00+02:00` and books as the 03:00 slot, and no instant is the missing hour.
7. The grid, timing, opening hours, and seat rules are compute functions over values in `services/scheduling`, each limit (30 days, the one hour slot) a named constant beside its rule; the store holds no product rule.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint.exe run ./...` pass; one signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Slot grid, Bookings, Concurrency, Storage). No tests: the user asked for none.

Quoted from the user: "A one hour grid, on the hour, the same for every room. A booking is one slot." "A booking takes one seat, and a slot holds up to capacity bookings." "At most 30 days ahead, and never a slot that has already started. A person can't hold two bookings for the same hour, in any room." "One time zone for the whole system, from config. ... Handle DST days correctly." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the slot grid, timing and opening hours checks, the seat rule, the booking status type, booking. `repositories/scheduling`: the bookings table queries and the write transaction. `migrations`: the table. `server/rest`: `POST /bookings`, the booking response, six problem codes. `app`: passing `cfg.Location` to scheduling.
- **Dependency.** No new edge.
- **Boundary.** RFC 3339 text to `time.Time` in rest; `time.Time` to `scheduling.SlotStart` in scheduling; UTC unix seconds and rows to `scheduling.Booking` in the store; `time.Time` to RFC 3339 in the system zone in rest.
- **Seam.** `POST /bookings` on the running binary.
- **Reuse.** `Service`, `ServiceConfig`, `Store`, `NewService` (`services/scheduling/service.go`), `Room`, `RoomID`, `Capacity`, `OpeningHours`, `HourRange` (`services/scheduling/room.go`), `ErrRoomNotFound` (`services/scheduling/errors.go`), `Store`, `rollbackOnExit`, `findRoomSQL`, `scanRoomRow` (`repositories/scheduling/rooms.go`), `accounts.Caller`, `accounts.AccountID`, `authenticated`, `decodeJSON`, `writeJSON`, `toAppError`, `Dependencies.Location` (`server/rest`), `handleSignIn`'s time formatting (`server/rest/sessions.go`). Library: `time.Time.In`, `time.Time.AddDate`, `time.Parse(time.RFC3339, ...)`, `database/sql` `BeginTx` (write lock at begin).

### Function plan

`services/scheduling/`

```go
// slot.go
const slotLength = time.Hour
const bookingHorizonDays = 30
type SlotStart struct{ at time.Time }            // UTC instant on a local hour boundary; only parseSlotStart makes one
func (s SlotStart) Time() time.Time
func (s SlotStart) End() time.Time
func parseSlotStart(raw time.Time, location *time.Location) (SlotStart, error)   // ErrSlotNotOnGrid
func checkSlotTiming(slot SlotStart, now time.Time, location *time.Location) error // ErrSlotStarted, ErrSlotBeyondHorizon
func isWithinOpeningHours(hours OpeningHours, slot SlotStart, location *time.Location) bool
func hasFreeSeat(confirmed int, capacity Capacity) bool

// booking.go
type BookingID int64
type BookingStatus string
const (
	BookingConfirmed BookingStatus = "confirmed"
	BookingCancelled BookingStatus = "cancelled"
)
type Booking struct {
	ID          BookingID
	RoomID      RoomID
	RoomName    RoomName
	AccountID   accounts.AccountID
	Slot        SlotStart
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time      // meaningful only when Status is BookingCancelled
}
type BookingInput struct {
	RoomID    RoomID
	SlotStart time.Time
}
type NewBooking struct {
	RoomID    RoomID
	AccountID accounts.AccountID
	Slot      SlotStart
	CreatedAt time.Time
}

// errors.go: ErrSlotNotOnGrid, ErrSlotStarted, ErrSlotBeyondHorizon,
// ErrOutsideOpeningHours, ErrAlreadyBookedThatHour, ErrSlotFull

// service.go
type Store interface {
	... existing ...
	InWriteTx(ctx context.Context, work func(tx WriteTx) error) error
}
type WriteTx interface {
	FindRoom(ctx context.Context, id RoomID) (Room, error)                                  // ErrRoomNotFound
	HoldsBookingAt(ctx context.Context, account accounts.AccountID, slot SlotStart) (bool, error)
	CountConfirmed(ctx context.Context, room RoomID, slot SlotStart) (int, error)
	InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)                 // ErrAlreadyBookedThatHour on the unique index
}
// ServiceConfig and Service gain Location *time.Location.

func (s *Service) Book(ctx context.Context, caller accounts.Caller, input BookingInput) (Booking, error)
//   slot, err := parseSlotStart(input.SlotStart, s.location)
//   checkSlotTiming(slot, s.now(), s.location)
//   var booking Booking
//   s.store.InWriteTx(ctx, func(tx WriteTx) error { booking, err = s.bookInTx(ctx, tx, caller.AccountID, input.RoomID, slot); return err })

func (s *Service) bookInTx(ctx context.Context, tx WriteTx, account accounts.AccountID, roomID RoomID, slot SlotStart) (Booking, error)
//   room := tx.FindRoom                                   -> ErrRoomNotFound
//   !isWithinOpeningHours(room.Hours, slot, s.location)   -> ErrOutsideOpeningHours
//   tx.HoldsBookingAt(account, slot)                      -> ErrAlreadyBookedThatHour
//   !hasFreeSeat(tx.CountConfirmed(room.ID, slot), room.Capacity) -> ErrSlotFull
//   booking := tx.InsertBooking(NewBooking{room.ID, account, slot, s.now()})
//   booking.RoomName = room.Name   (the insert writes no name; the room read above has it)
//   return booking
```

`repositories/scheduling/bookings.go`: `InWriteTx` begins a transaction, hands a `WriteTx` over it to the work, commits on nil and rolls back on any other exit (`rollbackOnExit`); the `WriteTx` methods. `FindRoom` in the transaction and `Store.FindRoom` share one query function over an interface both `*sql.DB` and `*sql.Tx` satisfy. `InsertBooking` uses `ON CONFLICT DO NOTHING RETURNING id`; no row back means `ErrAlreadyBookedThatHour`.

`server/rest/bookings.go`

```go
type bookingRequest struct{ RoomID *int64; SlotStart *string }   // json "room_id", "slot_start"
type bookingResponse struct{ ID, RoomID int64; RoomName, SlotStart, SlotEnd, Status, CreatedAt string; CancelledAt *string }
func toBookingInput(request bookingRequest) (scheduling.BookingInput, error)   // invalid_request / invalid_field slot_start
func toBookingResponse(booking scheduling.Booking, location *time.Location) bookingResponse
func handleBook(service *scheduling.Service, location *time.Location) callerHandler
```

`problems.go`: `SlotNotOnGrid`, `SlotStarted`, `SlotBeyondHorizon`, `OutsideOpeningHours` (422), `AlreadyBookedThatHour`, `SlotFull` (409), mapped in `toAppError`. `allowedMethods` knows `/bookings`. One RFC 3339 formatter in the system zone serves sessions and bookings.

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the 201 body, one request per refusal with its body, the 400s, the two concurrency runs with row counts, the DST scratch output. Name the function that handles each What Breaks line for a server and a store, or why it does not apply. The commit hash.
