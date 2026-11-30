# Brief: E04/S02/T01 Cancel

Read `ARCHITECTURE.md` first (its Bookings default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `POST /v1/bookings/{bookingID}/cancel` by the owner answers 200 with the booking: `status` `cancelled` and `cancelled_at` equal to the clock's now (through `formatInstant`); a confirmed booking's response has `"cancelled_at": null`. Afterwards the day view shows the seat free, the booking is gone from `GET /v1/me/bookings`, and the same person can book that slot again.
   Test: `tests/bookings/cancel_positive_test.go`, a capacity 1 slot booked, cancelled, then booked again by the same person (201), observing each step. Missing: 404.
2. Refused, checked in this order: another person's booking (the admin's included) or a missing id or a non numeric id, 404 `booking_not_found`, with bodies equal except `instance` and `request_id`; an already cancelled booking, 409 `booking_cancelled`; a booking whose slot start is at or before now, 409 `slot_started`. Without a token, 401. After each refusal the booking reads back unchanged.
   Test: `tests/bookings/cancel_negative_test.go`, one table, a row per case. Missing: the other person's cancel answers 200.
3. The booking state rule is a table test beside its code: every state and every event (`cancel`, `reschedule`), with the next state or the refusal.
   Test: `services/booking/booking_state_test.go`.
4. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/booking_state.go`: the one function owning booking transitions. `services/booking/cancel.go`: `Cancel`. `repositories/booking/bookings.go`: find a booking, write a cancellation. `server/rest/bookings.go`: the route; `cancelled_at` in the response.

Dependency, Boundary: none new.

Seam: the route through `testapp.New`; the state rule beside its code.

Reuse: `Booking`, `BookingStatus`, `StatusConfirmed`, `StatusCancelled`, `Atomically`, `Tx`, `ErrSlotStarted`, `toBookingResponse`, `formatInstant`, `signedIn`, the harness.

### Function plan

Top, `Service.Cancel(ctx, caller, id)`: `Atomically(func(tx) { b := tx.FindBooking(id)` (absent, or `b.UserID != caller.ID`: `ErrBookingNotFound`); `next := nextBookingStatus(b.Status, eventCancel)` (refusal returned); `b.Slot.Start()` not after now: `ErrSlotStarted`; `tx.WriteStatus(id, next, now)` `})`; return the updated booking.

- `type bookingEvent int` with `eventCancel`, `eventReschedule`.
- `func nextBookingStatus(current BookingStatus, event bookingEvent) (BookingStatus, error)`: confirmed + cancel is cancelled; confirmed + reschedule is confirmed; cancelled + either is `ErrBookingCancelled`; an unknown status or event is an error, never a default.
- `var ErrBookingNotFound`, `var ErrBookingCancelled`.
- `Tx` gains `FindBooking(ctx, BookingID) (Booking, error)` (returns `ErrBookingNotFound` when absent) and `WriteStatus(ctx, BookingID, BookingStatus, at time.Time) (Booking, error)` (sets `cancelled_at` to `at` when the status is cancelled; the only code that writes `status`).
- rest: `parseBookingID` (not a positive integer is `ErrBookingNotFound`); `bookingNotFound` 404 and `bookingCancelled` 409 in `toProblem`; `cancelled_at` is `null` unless the status is cancelled.

Quoted from the user: "Only the owner cancels or reschedules, until the slot starts."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code. List the files created or changed. Give the final output of the commands in Must 4.
