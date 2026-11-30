# Brief: E03/S02/T02 Day view

## Must

1. `GET /rooms/{room_id}/slots?date=YYYY-MM-DD` by a signed in caller answers 200 with `{"room_id", "date", "slots": [...]}`. Each slot is `{"start", "end", "capacity", "seats_taken"}`, times RFC 3339 in the system zone, `seats_taken` counting confirmed bookings in that room and slot. Slots are in time order.
2. The slots are every instant of that local date in the system zone that falls on a local whole hour, stepping by real hours from the start of the local day, whose local hour is at least the opening hour and less than the closing hour of that local weekday. A closed weekday gives `"slots": []`.
3. On a day clocks go forward the skipped local hour has no slot; on a day clocks go back the repeated local hour gives two slots with different offsets, each counting its own bookings. Show both for `Europe/Berlin` on 2027-03-28 and 2026-10-25 with a room open 0 to 24 on Sundays.
4. Any date is accepted, past or future. A missing `date`, or one `time.Parse(time.DateOnly, ...)` refuses, answers 400 `invalid_date`. An unknown or deleted room, or a `room_id` that is not a positive integer, answers 404 `room_not_found`.
5. For the admin, each slot also has `"booked_by": [<email>, ...]`, the email of each confirmed booking in that slot ordered by booking id, and `[]` for a slot with none. For anyone else the `booked_by` key is absent.
6. Emails come from the accounts service through a port scheduling declares; the scheduling store never reads the accounts table for them, and one day view makes at most one email lookup.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Slots and time" and "Day view" decisions bind this task.

### Change map

- **Responsibility.** `services/scheduling/slot.go`: `LocalDate` and `Grid.SlotsOn`. `services/scheduling/day_view.go` (new): the day view types and `Service.DayView`. `services/scheduling/service.go`: the `AccountDirectory` port, `NewService` takes it, `Tx` grows. `services/accounts/directory.go` (new): `Service.EmailsByID`. `services/accounts/service.go`: the `Store` port grows. `repositories/accounts/store.go`: the email lookup. `repositories/scheduling/bookings.go`: the confirmed bookings in a time range of a room. `server/rest/day_view.go` (new): the route and its shapes. `server/rest/problem.go`: `invalid_date`. `server/rest/router.go`, `app/app.go`: wiring (app passes the accounts service as the directory).
- **Dependency.** scheduling -> accounts (allowed: types only; the directory is an interface scheduling declares, satisfied by `*accountsservice.Service`). No new edge. The scheduling store never imports the accounts store.
- **Boundary.** The `date` query value becomes `scheduling.LocalDate` in rest. Rows become `Booking` in the store. The result becomes JSON in rest with `formatInstant`.
- **Seam.** `GET /rooms/{room_id}/slots`.
- **Reuse.** `Grid`, `SlotStart`, `SlotStart.End`, `slotLength`, `OpeningHours`, `HourRange`, `Booking`, `BookingConfirmed`, `Tx.FindActiveRoom`, `Store.InTransaction`, `ErrRoomNotFound` (`services/scheduling/`); `accountsservice.Account`, `AccountID`, `Email`, `RoleAdmin`; `roomIDFromPath`, `formatInstant`, `callerFrom`, `requireSignedIn`, `writeJSON`, `WriteProblem`, `NewAppError`, `newProblemCode` (`server/rest/`).

### Function plan

```go
// services/scheduling/day_view.go
type SlotView struct {
	Start     SlotStart
	Capacity  Capacity
	Seats     int
	BookedBy  []accountsservice.Email // nil unless the viewer is the admin
}
type DayView struct {
	RoomID RoomID
	Date   LocalDate
	Slots  []SlotView
}

func (s *Service) DayView(ctx context.Context, viewer accountsservice.Account, roomID RoomID, date LocalDate) (DayView, error) {
	var room Room
	var bookings []Booking
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		room, err = tx.FindActiveRoom(ctx, roomID)
		from, to := s.grid.DayBounds(date)
		bookings, err = tx.ConfirmedBookingsBetween(ctx, room.ID, from, to)
		return err
	})
	views := slotViews(s.grid.SlotsOn(date, room.Hours), room.Capacity, bookings)
	if viewer.Role == accountsservice.RoleAdmin {
		err = s.attachBookers(ctx, views, bookings) // one EmailsByID call for every account in bookings
	}
	return DayView{RoomID: room.ID, Date: date, Slots: views}, err
}
func slotViews(slots []SlotStart, capacity Capacity, bookings []Booking) []SlotView
func (s *Service) attachBookers(ctx context.Context, views []SlotView, bookings []Booking) error
```

```go
// services/scheduling/slot.go
type LocalDate struct {
	Year  int
	Month time.Month
	Day   int
}
// DayBounds gives the UTC instants of the start of date and of the next date, in the system zone.
func (g Grid) DayBounds(date LocalDate) (from, to time.Time)
func (g Grid) SlotsOn(date LocalDate, hours OpeningHours) []SlotStart
```

```go
// services/scheduling/service.go
type AccountDirectory interface {
	EmailsByID(ctx context.Context, ids []accountsservice.AccountID) (map[accountsservice.AccountID]accountsservice.Email, error)
}
func NewService(store Store, clock Clock, grid Grid, directory AccountDirectory) *Service
// Tx gains: bookings with slot_start in [from, to), confirmed only, ordered by slot_start then id
ConfirmedBookingsBetween(ctx context.Context, room RoomID, from, to time.Time) ([]Booking, error)
```

```go
// services/accounts/directory.go
func (s *Service) EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error) // empty ids -> empty map, no query
// services/accounts/service.go, Store gains:
EmailsByID(ctx context.Context, ids []AccountID) (map[AccountID]Email, error)
// repositories/accounts/store.go: one query with one bound parameter per id (placeholders built by count, never by joining values)
```

```go
// server/rest/day_view.go
type slotResponse struct{ Start string `json:"start"`; End string `json:"end"`; Capacity int `json:"capacity"`; SeatsTaken int `json:"seats_taken"`; BookedBy *[]string `json:"booked_by,omitempty"` }
type dayViewResponse struct{ RoomID int64 `json:"room_id"`; Date string `json:"date"`; Slots []slotResponse `json:"slots"` }
func dayViewHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
func localDateFromQuery(r *http.Request, name string) (schedulingservice.LocalDate, error) // invalid_date; the export task reuses it
func dayViewResponseFrom(view schedulingservice.DayView, location *time.Location, viewerIsAdmin bool) dayViewResponse
```

`slots` is `[]` not `null` when empty; `booked_by` is `[]` not `null` for the admin. Add `invalid_date` (400) to `problem.go`, raised by rest.

### Rules

From the user, this session: "In the day view anyone signed in sees how many seats are taken in each slot, in any room. Admins also see who booked." "Handle DST days correctly." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For each What Breaks line under "A Server That Accepts Requests", "A Store", "Text Built For Another Parser", and "A Duty Owed On Every Exit", name the function that handles it, or say why it does not apply; every line gets an answer.
