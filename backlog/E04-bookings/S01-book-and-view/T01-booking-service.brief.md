# Brief: E04/S01/T01 Booking service, part 2 of 2: day view and my bookings

Part 1 (grid, rules, `Book`) is accepted as `3da25bd`. This part completes the task.

## Must

1. `slotsOn(hours OpeningHours, date LocalDate, location *time.Location) []time.Time` returns, in increasing order, every instant at or after the start of `date` in `location` and before the start of the next date, whose local time is on the hour and that `slotOpen` accepts.
   Test: in `Europe/Berlin`, a room open every day 0 to 24: `2026-06-01` gives 24 slots; `2026-03-29` (spring forward) gives 23, with no 02:00 local; `2026-10-25` (fall back) gives 25, two of them at 02:00 local with instants one hour apart. Open Monday 8 to 18: `2026-06-01` gives 10 slots, 08:00 to 17:00 local; Tuesday `2026-06-02` with Tuesday closed gives none.
   Missing: stepping local wall hours 0 to 23 gives 24 on both DST days.
2. `Service.DayView(ctx, caller accounts.Caller, roomID RoomID, date LocalDate) ([]DaySlot, error)` returns one `DaySlot` per instant of `slotsOn` for the room's hours, each with `Start`, `End` (start plus `slotLength`, 60 minutes elapsed), `Capacity` (the room's), and `Taken` (confirmed bookings of that room starting at that instant). Any date is accepted, past ones included. A missing or deleted room returns `ErrRoomNotFound`.
   Test: fake store, room capacity 3 open Monday 8 to 18; two confirmed bookings at 10:00 and one at 11:00 on `2026-06-01`, one cancelled at 12:00, one confirmed at 10:00 in another room; a member's day view of `2026-06-01` gives 10 slots with `Taken` 2 at 10:00, 1 at 11:00, 0 at 12:00 and elsewhere; an unknown room gives `ErrRoomNotFound`.
   Missing: the cancelled booking counts at 12:00, or the other room's booking counts at 10:00.
3. For a caller with `accounts.RoleAdmin`, each `DaySlot.Bookings` lists the slot's confirmed bookings as `SlotBooking{ID BookingID, Email accounts.Email}` in the store's order, an empty non nil slice where there are none; the emails come in one call to the `EmailDirectory` port with the distinct account IDs of that day. For a member, `Bookings` is nil for every slot and the port is not called.
   Test: the Must 2 state; the admin's view shows both 10:00 bookings with their emails and an empty list at 09:00; the member's shows nil everywhere and the fake directory records no call.
   Missing: the member sees emails.
4. A failing `EmailDirectory` call returns its error from `DayView`; an account ID absent from the returned map returns an error naming the booking ID, never an empty email.
   Test: rows in the negative day view file: directory error; map missing one ID.
5. `Service.MyBookings(ctx, caller accounts.Caller, from, to *LocalDate) ([]BookingListing, error)` returns the caller's bookings, confirmed and cancelled, whose start is at or after the start of `from` and before the start of the day after `to` (both inclusive local dates), in the store's order (by start). A nil `from` is today's local date (`Deps.Now` in `Deps.Location`); a nil `to` is `from` plus 30 days.
   Test: fake store with the caller's bookings on today, today plus 30, today plus 31, one cancelled on today plus 2, and another account's on today; no dates gives the three of the caller within range, cancelled included; `from` only (today plus 31) gives the plus 31 booking; both given gives exactly that window.
6. `to` before `from` returns `*ValidationError` with field `to`, code `before_from`; `to` more than 366 days after `from` returns `*ValidationError` with field `to`, code `range_too_long`; exactly 366 days is accepted. Neither calls the store.
   Test: rows in the negative my bookings file; plus a positive row at 366.
7. `Booking` gains `CancelledAt time.Time`, the zero time while confirmed. `BookingListing` is `{Booking Booking; RoomName string}`.
8. `Store` gains `ConfirmedBookingsInRoom(ctx context.Context, roomID RoomID, from, to time.Time) ([]Booking, error)` (confirmed, start in [from, to), by start then created at) and `BookingsOf(ctx context.Context, account accounts.AccountID, from, to time.Time) ([]BookingListing, error)` (all states, start in [from, to), by start). The fake store implements both to that contract. The sqlite store in `repositories/booking` gains both as typed placeholders returning its sentinel, which is renamed from `ErrBookNotBuilt` to `ErrBookingsNotBuilt` (text `bookingrepo: bookings are not built`), with the placeholder test extended to the two reads.
9. `Deps` gains `Emails EmailDirectory`, with `EmailDirectory` declared in `services/booking` as `EmailsByID(ctx context.Context, ids []accounts.AccountID) (map[accounts.AccountID]accounts.Email, error)`. `cmd/server/main.go` passes the accounts service; the rest test wiring in `server/rest/rooms_helpers_test.go` passes it too.
10. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Hour grid, Bookings: day view and my bookings) holds the rules.

Change map:
- Responsibility: `services/booking/grid.go` gains `slotsOn`, `slotLength`, and the `LocalDate` helpers it needs (start of a date in a zone, days between dates). A new `day_view.go` holds `DaySlot`, `SlotBooking`, `DayView`, and the email lookup. A new `my_bookings.go` holds `MyBookings` and the range rule. `booking.go` gains `CancelledAt` and `BookingListing`; `store.go` the two reads and `EmailDirectory`; `service.go` the `Emails` dependency; `errors.go` the fields `from`, `to` and the codes `before_from`, `range_too_long`, following the existing constants. `repositories/booking/bookings.go` the placeholders.
- Dependency: `booking -> accounts`, as listed; the port keeps `booking` from calling `accounts.Service` directly. `cmd -> accounts, booking`, as listed.
- Boundary: dates arrive as `LocalDate` already parsed by rest; instants for the store are the starts of local dates in `Deps.Location`.
- Seam: `booking.Service` with the fake store and a fake `EmailDirectory`; `slotsOn` by table tests.
- Reuse: `LocalDate`, `localDateOf`, `addDays`, `isAfter`, `slotOpen`, `onHour` (`grid.go`); `Booking`, `State` constants, `Room`, `RoomID`, `ValidationError`, `FieldProblem`, `ErrRoomNotFound`, the fake store (`services/booking`); `accounts.Caller`, `accounts.RoleAdmin`, `accounts.Email`, `accounts.AccountID`; `accounts.Service.EmailsByID` (`services/accounts/service.go`) as the production directory.

Function plan, in fill order:

```go
func (s *Service) DayView(ctx context.Context, caller accounts.Caller, roomID RoomID, date LocalDate) ([]DaySlot, error) {
	room, err := s.store.RoomByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	starts := slotsOn(room.Hours, date, s.location)
	from, to := date.startIn(s.location), date.addDays(1).startIn(s.location)
	confirmed, err := s.store.ConfirmedBookingsInRoom(ctx, roomID, from, to)
	if err != nil {
		return nil, err
	}
	slots := daySlots(room, starts, confirmed)
	if caller.Role != accounts.RoleAdmin {
		return slots, nil
	}
	return s.withBookingEmails(ctx, slots, confirmed)
}

func (s *Service) MyBookings(ctx context.Context, caller accounts.Caller, from, to *LocalDate) ([]BookingListing, error) {
	first, last, err := bookingRange(localDateOf(s.now(), s.location), from, to)
	if err != nil {
		return nil, err
	}
	return s.store.BookingsOf(ctx, caller.ID, first.startIn(s.location), last.addDays(1).startIn(s.location))
}
```

- `(d LocalDate) startIn(location *time.Location) time.Time`: the instant of local midnight of `d`, as `time.Date` gives it.
- `slotsOn(hours OpeningHours, date LocalDate, location *time.Location) []time.Time`: compute; how it walks the day is yours, Must 1 is the result.
- `daySlots(room Room, starts []time.Time, confirmed []Booking) []DaySlot`: compute; members' shape, `Bookings` nil.
- `(s *Service) withBookingEmails(ctx context.Context, slots []DaySlot, confirmed []Booking) ([]DaySlot, error)`: one `EmailsByID` call, then fills `Bookings` per Must 3 and 4.
- `bookingRange(today LocalDate, from, to *LocalDate) (LocalDate, LocalDate, error)`: compute; defaults and Must 6. The 30 day default and the 366 day limit are named constants; the 30 day booking limit of part 1 is the same constant if it already is one.

Tests: positive and negative files for the grid (extend), the day view, and my bookings.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Handle DST days correctly." "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
