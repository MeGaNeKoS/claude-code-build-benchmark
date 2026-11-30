# Brief: E03/S02/T01 Book a seat

## Must

1. `POST /bookings` by a signed in caller with JSON `{"room_id": <int>, "slot_start": "<RFC 3339>"}` answers 201 with `{"id", "room_id", "slot_start", "slot_end", "status": "confirmed", "created_at"}`; every time in a response is RFC 3339 in the system time zone from config. `slot_end` is `slot_start` plus one hour of real time.
2. A `slot_start` that `time.Parse(time.RFC3339, ...)` refuses answers 400 `invalid_slot_start`. A missing `room_id` or `slot_start`, an unknown field, or malformed JSON answers 400 `request_invalid` as on the other routes.
3. A slot start is valid only when its offset equals the system zone's offset at that instant and, in the system zone, its minute, second, and fraction are zero. Anything else answers 422 `slot_not_on_hour` with a detail saying the start must be a whole hour written with the system zone's offset. So on a day clocks go forward the skipped hour cannot be written and is refused, and on a day clocks go back the two repeated hours are told apart by their offsets and are two distinct slots.
4. Each refusal below answers problem+json with its code, checked in this order, inside one transaction with the insert:
   1. unknown or deleted room, or a `room_id` that is not a positive integer: 404 `room_not_found`;
   2. the slot start is at or before the clock's time: 422 `slot_started`;
   3. the slot's local date is later than the clock's local date plus 30 calendar days: 422 `slot_too_far_ahead`;
   4. the slot's local hour is not at least the opening hour and less than the closing hour of that local weekday, or the weekday is closed: 422 `outside_opening_hours`;
   5. the caller holds a confirmed booking with the same slot start in any room: 409 `already_booked_this_hour`;
   6. the room's confirmed bookings for that slot equal its capacity: 409 `slot_full`, detail saying the slot's waitlist is open.
5. One person holds at most one confirmed booking per slot start, enforced by a partial unique index; a violation that reaches the insert answers 409 `already_booked_this_hour`.
6. Many simultaneous requests for a slot's last seat produce exactly one 201; many simultaneous requests by one person for one slot start in different rooms produce exactly one 201. Show both with concurrent requests and report the status counts.
7. A new reversible migration `migrations/00006_bookings.sql` creates `bookings(id INTEGER PRIMARY KEY, room_id INTEGER NOT NULL REFERENCES rooms(id), account_id INTEGER NOT NULL REFERENCES accounts(id), slot_start INTEGER NOT NULL, status TEXT NOT NULL CHECK (status IN ('confirmed', 'cancelled')), created_at INTEGER NOT NULL, cancelled_at INTEGER, CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL)))`, a unique index on `(account_id, slot_start)` where `status = 'confirmed'`, and an index on `(room_id, slot_start, status)`. Instants are UTC Unix seconds.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Slots and time" and "Bookings" decisions bind this task; Must 3 is the lead's reading of how a slot start is written, and it holds.

### Change map

- **Responsibility.** `services/scheduling/slot.go` (new): the slot grid in the system zone, `SlotStart`, the slot length, the horizon, the on hour, started, horizon, and opening hours rules. `services/scheduling/booking.go` (new): booking id, status, `Booking`, `NewBooking`, `SlotOccupancy`, the seat and one per hour rules. `services/scheduling/book.go` (new): the `Book` use case. `services/scheduling/service.go`: `NewService` takes the grid; `Tx` grows. `services/scheduling/errors.go`: the new errors. `repositories/scheduling/bookings.go` (new): booking queries and row mapping. `server/rest/bookings.go` (new): the route and its shapes. `server/rest/problem.go`: codes and mappings. `server/rest/router.go`: `Dependencies.Location`; the route. `app/app.go`: wiring the grid and the location.
- **Dependency.** scheduling -> accounts (allowed; for `accountsservice.AccountID` only). Otherwise unchanged.
- **Boundary.** The RFC 3339 string becomes a `time.Time` in rest and a `SlotStart` only in `Grid.ParseSlotStart`. Rows become `Booking` in the store. Instants leave as RFC 3339 in the system zone in rest, using `Dependencies.Location`.
- **Seam.** `POST /bookings`.
- **Reuse.** `Service`, `Store.InTransaction`, `Tx.FindActiveRoom`, `Room`, `OpeningHours`, `HourRange`, `Capacity`, `RoomID`, `ErrRoomNotFound`, `Clock` (`services/scheduling/`); `transaction`, `settleTransaction`, `isUniqueViolation` (`repositories/scheduling/store.go`); `decodeJSONBody`, `writeJSON`, `missingFieldError`, `WriteProblem`, `NewAppError`, `toAppError`, `newProblemCode`, `requireSignedIn`, `callerFrom` (`server/rest/`); `accountsservice.AccountID`; `config.Config.Location`.

### Function plan

```go
// services/scheduling/book.go
type BookRequest struct {
	RoomID    RoomID
	SlotStart time.Time
}

func (s *Service) Book(ctx context.Context, caller accountsservice.AccountID, request BookRequest) (Booking, error) {
	slot, err := s.grid.ParseSlotStart(request.SlotStart) // ErrSlotNotOnHour
	now := s.clock.Now()
	var booking Booking
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		room, err := tx.FindActiveRoom(ctx, request.RoomID)                    // ErrRoomNotFound
		err = s.grid.CheckBookableSlot(room.Hours, slot, now)                  // ErrSlotStarted, ErrSlotTooFarAhead, ErrOutsideOpeningHours
		occupancy, err := tx.SlotOccupancy(ctx, room.ID, slot, caller)
		err = checkSeatForCaller(occupancy, room.Capacity)                     // ErrAlreadyBookedThisHour, ErrSlotFull
		booking, err = tx.InsertBooking(ctx, NewBooking{RoomID: room.ID, AccountID: caller, SlotStart: slot, CreatedAt: now}) // ErrAlreadyBookedThisHour on the unique index
		return err
	})
	return booking, err
}
```

```go
// services/scheduling/slot.go
const ( slotLength = time.Hour; bookingHorizonDays = 30 )

type SlotStart struct{ instant time.Time } // a UTC instant on the grid; only Grid makes one
func (s SlotStart) Time() time.Time         // UTC
func (s SlotStart) End() time.Time

type Grid struct{ location *time.Location }
func NewGrid(location *time.Location) Grid
func (g Grid) ParseSlotStart(raw time.Time) (SlotStart, error)
// SlotStartFromStored rebuilds a SlotStart from a stored instant, for the store's row mapping.
func SlotStartFromStored(instant time.Time) SlotStart
// CheckBookableSlot applies, in order: started, horizon, opening hours.
func (g Grid) CheckBookableSlot(hours OpeningHours, slot SlotStart, now time.Time) error
func hasStarted(slot SlotStart, now time.Time) bool
func (g Grid) isBeyondHorizon(slot SlotStart, now time.Time) bool       // compares local calendar dates
func (g Grid) isWithinOpeningHours(hours OpeningHours, slot SlotStart) bool
```

```go
// services/scheduling/booking.go
type BookingID int64
type BookingStatus string
const ( BookingConfirmed BookingStatus = "confirmed"; BookingCancelled BookingStatus = "cancelled" )

type Booking struct {
	ID          BookingID
	RoomID      RoomID
	AccountID   accountsservice.AccountID
	SlotStart   SlotStart
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time // zero unless Status is BookingCancelled
}
type NewBooking struct {
	RoomID    RoomID
	AccountID accountsservice.AccountID
	SlotStart SlotStart
	CreatedAt time.Time
}
type SlotOccupancy struct {
	ConfirmedSeats          int
	CallerBookedThisHour    bool // a confirmed booking of the caller at this slot start, any room
}
func checkSeatForCaller(occupancy SlotOccupancy, capacity Capacity) error // one per hour first, then seats
```

```go
// services/scheduling/service.go
func NewService(store Store, clock Clock, grid Grid) *Service
// Tx gains:
SlotOccupancy(ctx context.Context, room RoomID, slot SlotStart, caller accountsservice.AccountID) (SlotOccupancy, error)
InsertBooking(ctx context.Context, booking NewBooking) (Booking, error)
```

```go
// repositories/scheduling/bookings.go
func (t *transaction) SlotOccupancy(ctx context.Context, room schedulingservice.RoomID, slot schedulingservice.SlotStart, caller accountsservice.AccountID) (schedulingservice.SlotOccupancy, error)
func (t *transaction) InsertBooking(ctx context.Context, booking schedulingservice.NewBooking) (schedulingservice.Booking, error)
```

```go
// server/rest/bookings.go
type bookBody struct{ RoomID *int64 `json:"room_id"`; SlotStart *string `json:"slot_start"` }
type bookingResponse struct{ ID int64 `json:"id"`; RoomID int64 `json:"room_id"`; SlotStart string `json:"slot_start"`; SlotEnd string `json:"slot_end"`; Status string `json:"status"`; CreatedAt string `json:"created_at"` }
func bookHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
func bookRequestFrom(body bookBody) (schedulingservice.BookRequest, error) // missing field -> request_invalid; bad time -> invalid_slot_start; room_id not positive -> ErrRoomNotFound
func bookingResponseFrom(booking schedulingservice.Booking, location *time.Location) bookingResponse
func formatInstant(instant time.Time, location *time.Location) string // RFC 3339 in the system zone; every later route uses it
```

`toAppError` maps `ErrSlotNotOnHour`, `ErrSlotStarted`, `ErrSlotTooFarAhead`, `ErrOutsideOpeningHours` to 422, `ErrAlreadyBookedThisHour` and `ErrSlotFull` to 409, each with a detail sentence. `invalid_slot_start` (400) is raised by rest. `app.Build` passes `schedulingservice.NewGrid(cfg.Location)` and puts `cfg.Location` in `Dependencies`.

### Rules

From the user, this session: "A one hour grid, on the hour, the same for every room. A booking is one slot. At most 30 days ahead, and never a slot that has already started. A person can't hold two bookings for the same hour, in any room." "Handle DST days correctly." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For 3, show a forward day and a back day in `Europe/Berlin` (2027-03-28 and 2026-10-25 are outside the 30 day horizon from today, so show those through the parsing rule with a clock you can reason about, or say what you ran instead). For 6, give the status counts. For each What Breaks line under "A Server That Accepts Requests", "A Store", and "A Duty Owed On Every Exit", name the function that handles it, or say why it does not apply; every line gets an answer.
