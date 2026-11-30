# Brief: E03/S02/T02 Day view

## Must

1. `GET /rooms/{id}/days/{date}` by anyone signed in, with `date` as `YYYY-MM-DD`, answers 200 with `{"room_id", "date", "slots": [...]}`. Each slot is `{"start", "end", "capacity", "seats_taken"}` with times in RFC 3339 in the system zone; `seats_taken` counts confirmed bookings only. Slots are every slot of that local date whose local start hour is within the weekday's `[open, close)`, in time order. Any date, past or future, is allowed.
2. For the admin, every slot also has `"bookers": [...]`, the emails of its confirmed bookers ordered by booking creation (empty array when none). For anyone else no slot has a `bookers` key and no email appears anywhere in the body.
3. A closed weekday answers `"slots": []`.
4. With `ROOMBOOKING_TIMEZONE=Europe/Berlin` and a room open 0 to 24 every day, `2027-10-31` lists 25 slots with `02:00+02:00` and `02:00+01:00` both present, and `2027-03-28` lists 23 slots with no `02:00` slot. Shown on the running binary (the dates are reachable since the view takes any date).
5. A date that is not `YYYY-MM-DD` or not a real calendar date (`2026-02-30`) is 400 `invalid_field` with field `date`; an unknown or deleted room, or a non positive id, is 404 `room_not_found`; no token is 401. `/rooms/{id}/days/{date}` answers 405 with `Allow` for methods other than `GET` and `HEAD`.
6. The bookings of the day are read in one query over `[start of local day, start of next local day)`; the emails come through `accounts.Service`, never by the scheduling store reading the `accounts` table.
7. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Defaults: Day view, Slot grid). No tests: the user asked for none.

Quoted from the user: "In the day view anyone signed in sees how many seats are taken in each slot, in any room. Admins also see who booked." "The day view and the CSV use it. Handle DST days correctly." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling`: the slots of a date, the day view, the rule that only the admin sees bookers. `services/accounts`: looking up emails for account ids. `repositories/scheduling`: the day's confirmed bookings. `repositories/accounts`: the email lookup. `server/rest`: the route, date parsing, the response.
- **Dependency.** No new edge: scheduling -> accounts already exists. scheduling declares the interface it needs from accounts and `app` passes the `*accounts.Service`.
- **Boundary.** `YYYY-MM-DD` text to `scheduling.Date` in rest; rows to `scheduling.DayBooking` in the store.
- **Seam.** `GET /rooms/{id}/days/{date}` on the running binary.
- **Reuse.** `SlotStart`, `parseSlotStart`, `isWithinOpeningHours`, `slotLength` (`services/scheduling/slot.go`), `Service`, `ServiceConfig`, `Store` (`services/scheduling/service.go`), `Room`, `OpeningHours` (`services/scheduling/room.go`), `Store.FindRoom` and its shared query (`repositories/scheduling`), `parseRoomID`, `toRoomResponse` pattern (`server/rest/rooms.go`), the RFC 3339 formatter (`server/rest/timestamps.go`), `authenticated`, `writeJSON`, `allowedMethods`. Library: `time.Parse("2006-01-02", ...)` (refuses day 30 of February), `time.Date` in the location, `time.Time.Add`.

### Function plan

`services/scheduling/`

```go
// day.go
type Date struct{ Year int; Month time.Month; Day int }
type DayBooking struct{ Slot SlotStart; AccountID accounts.AccountID }   // ordered by created_at from the store
type DaySlot struct {
	Slot      SlotStart
	Capacity  Capacity
	SeatsTaken int
	Bookers   []accounts.Email   // nil unless the caller is the admin
}
type DayView struct{ RoomID RoomID; Date Date; Slots []DaySlot }

func dayBounds(date Date, location *time.Location) (start, end time.Time)       // local midnight to next local midnight
func slotsOfDay(date Date, hours OpeningHours, location *time.Location) []SlotStart
//   every absolute hour from start to end whose local hour is within the weekday's range
func countBySlot(bookings []DayBooking) map[time.Time]int
func bookersBySlot(bookings []DayBooking, emails map[accounts.AccountID]accounts.Email) map[time.Time][]accounts.Email

// service.go
type AccountDirectory interface {
	EmailsOf(ctx context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error)
}
// ServiceConfig and Service gain Accounts AccountDirectory.
// Store gains ConfirmedBookingsBetween(ctx, room RoomID, start, end time.Time) ([]DayBooking, error).

func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date Date) (DayView, error)
//   room := s.store.FindRoom(ctx, roomID)
//   start, end := dayBounds(date, s.location)
//   bookings := s.store.ConfirmedBookingsBetween(ctx, room.ID, start, end)
//   emails := s.bookerEmails(ctx, caller, bookings)        // nil map unless caller.IsAdmin
//   return buildDayView(room, date, slotsOfDay(date, room.Hours, s.location), bookings, emails)
func (s *Service) bookerEmails(ctx context.Context, caller accounts.Caller, bookings []DayBooking) (map[accounts.AccountID]accounts.Email, error)
func buildDayView(room Room, date Date, slots []SlotStart, bookings []DayBooking, emails map[accounts.AccountID]accounts.Email) DayView
```

`services/accounts/service.go`: `func (s *Service) EmailsOf(ctx context.Context, ids []AccountID) (map[AccountID]Email, error)`, through a new accounts `Store` method `FindEmails(ctx, ids []AccountID)` (one query with a placeholder per id, never ids joined into the SQL text).

`server/rest/days.go`

```go
type dayViewResponse struct{ RoomID int64; Date string; Slots []daySlotResponse }   // json "room_id", "date", "slots"
type daySlotResponse struct{ Start, End string; Capacity, SeatsTaken int; Bookers *[]string } // "bookers" omitted when nil
func parseDate(raw string) (scheduling.Date, error)    // *AppError invalid_field "date"
func toDayViewResponse(view scheduling.DayView, location *time.Location) dayViewResponse
func handleDayView(service *scheduling.Service, location *time.Location) callerHandler
```

`app.Build` passes the accounts service as `Accounts` in the scheduling `ServiceConfig` (build accounts first).

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: a member's and the admin's body for the same day with bookings, a closed day, both DST days (slot count and the 02:00 entries), each refusal, the 405 header. The commit hash.
