# Brief: E04/S02/T01 Change booking service

## Must

1. `transition(current, next State) error` is the one function that owns booking state moves: `confirmed` to `cancelled` and `confirmed` to `confirmed` (a move) return nil; any move from `cancelled` returns `ErrBookingCancelled`; any other pair returns an error naming both states. No other code sets `Booking.State` except `newBooking`, which creates `confirmed`.
   Test: table rows for each pair of the two states, plus an unknown state value.
   Missing: the placeholder returns nil for every row.
2. `Service.CancelBooking(ctx, caller accounts.Caller, id BookingID) (Booking, error)` returns the booking with state `cancelled` and `CancelledAt` from `Deps.Now`, stored through the store's write transaction. It refuses, in this order: a booking of another account `ErrBookingNotFound`; a cancelled booking `ErrBookingCancelled`; a booking whose start is at or before now `ErrSlotStarted`. An unknown ID is `ErrBookingNotFound` from the store. A refusal stores nothing.
   Test: fake store rows: owner cancels a future booking (observe state, cancelled at, stored); another member's booking; unknown ID; already cancelled; start equal to now; start one second after now (accepted).
   Missing: another person's booking is cancelled.
3. A cancelled booking's seat is free at once: with a slot full at capacity 1, cancelling its booking lets another person `Book` that slot.
   Test: fake store, in the positive cancel file.
4. `Service.RescheduleBooking(ctx, caller accounts.Caller, id BookingID, roomID RoomID, start time.Time) (Booking, error)` moves the booking to the target room and start, keeping its ID, account, created at, and state, stored through the store's write transaction, and returns it. It refuses, in this order: another account's booking `ErrBookingNotFound`; a cancelled booking `ErrBookingCancelled`; a booking whose current start is at or before now `ErrSlotStarted`; a target equal to the current room and start `ErrRescheduleUnchanged`; a missing or deleted target room `ErrRoomNotFound`; then every rule of `Book` against the target, through `checkBooking`, in its order. A refusal stores nothing: the booking reads back with its old room and start.
   Test: fake store rows, one per refusal, each reading the booking back; plus accepted moves: to another hour in the same room, and to the same hour in another room (the moved booking does not count for the one per hour rule).
   Missing: the same hour in another room is refused `ErrAlreadyBookedThisHour`.
5. Another person's booking is refused `ErrBookingNotFound` before any other check, so a bad target room or a cancelled state does not reveal it exists.
   Test: another account's cancelled booking with an unknown target room: `ErrBookingNotFound`.
6. `Store` gains `CancelBooking(ctx context.Context, cancel BookingCancel) (Booking, error)` and `RescheduleBooking(ctx context.Context, move BookingMove) (Booking, error)` with the contracts below; the fake store implements both. The sqlite store gains typed placeholders returning an exported `ErrBookingChangesNotBuilt` (text `bookingrepo: booking changes are not built`), each tested to return it without calling `Decide`.
7. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./services/booking/... ./repositories/booking/...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Bookings, Storage) holds the rules. Promotion when a seat frees arrives with the waitlist epic; nothing here prepares for it.

Change map:
- Responsibility: `services/booking/booking.go` gains `transition`. A new `booking_change.go` holds `BookingCancel`, `BookingMove`, `MoveView`, `CancelBooking`, `RescheduleBooking`, and their decision functions. `store.go` gains the two methods; `errors.go` gains `ErrBookingNotFound`, `ErrBookingCancelled`, `ErrRescheduleUnchanged`. `repositories/booking/` gains the placeholders in a new `booking_changes.go`.
- Dependency: none new.
- Seam: `booking.Service` with the fake store; `transition` by table test.
- Reuse: `checkBooking`, `SlotView`, `Booking`, `State` constants, `newBooking`, `Book`, `ErrSlotStarted`, `ErrRoomNotFound`, the fake store and its booking helpers (`services/booking`); `accounts.Caller`.

Function plan, in fill order:

```go
type BookingCancel struct {
	ID     BookingID
	Decide func(current Booking) (Booking, error)
}

type MoveView struct {
	Current Booking
	Target  *SlotView
}

type BookingMove struct {
	ID     BookingID
	RoomID RoomID
	Start  time.Time
	Decide func(view MoveView) (Booking, error)
}

func (s *Service) CancelBooking(ctx context.Context, caller accounts.Caller, id BookingID) (Booking, error) {
	now := s.now()
	decide := func(current Booking) (Booking, error) {
		return cancelledBooking(current, caller.ID, now)
	}
	return s.store.CancelBooking(ctx, BookingCancel{ID: id, Decide: decide})
}

func (s *Service) RescheduleBooking(ctx context.Context, caller accounts.Caller, id BookingID, roomID RoomID, start time.Time) (Booking, error) {
	now := s.now()
	decide := func(view MoveView) (Booking, error) {
		return movedBooking(view, caller.ID, roomID, start, now, s.location)
	}
	return s.store.RescheduleBooking(ctx, BookingMove{ID: id, RoomID: roomID, Start: start, Decide: decide})
}
```

- `Store.CancelBooking` contract: in one write transaction, load the booking by ID (none is `ErrBookingNotFound`, without calling `Decide`); call `Decide`; on nil error write the returned booking's state and cancelled at; return it.
- `Store.RescheduleBooking` contract: in one write transaction, load the booking by ID (none is `ErrBookingNotFound`); load the target slot view for `RoomID` and `Start` as `Book` does, with the holder flag ignoring this booking, or `Target` nil when the room is missing or deleted; call `Decide`; on nil error write the returned booking's room and start; return it.
- `cancelledBooking(current Booking, caller accounts.AccountID, now time.Time) (Booking, error)`: compute; Must 2 order, the state through `transition`.
- `movedBooking(view MoveView, caller accounts.AccountID, roomID RoomID, start, now time.Time, location *time.Location) (Booking, error)`: compute; Must 4 order, the state through `transition`. Seven parameters break the card's limit of three: group them in one named structure, the shape is yours.

Tests: positive and negative files for the transition, cancel, and reschedule; extend the fake store.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
