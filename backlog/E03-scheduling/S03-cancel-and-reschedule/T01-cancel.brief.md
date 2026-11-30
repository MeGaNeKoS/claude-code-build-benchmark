# Brief: E03/S03/T01 Cancel

## Must

1. `POST /bookings/{booking_id}/cancel` by the booking's owner, before its slot starts, answers 200 with the booking response of `POST /bookings` plus `"cancelled_at"` (RFC 3339, system zone) and `"status": "cancelled"`. A confirmed booking in any response has no `cancelled_at` key.
2. Afterwards the seat is free: the day view counts one fewer, and another person can book that slot.
3. A booking that does not exist, a `booking_id` that is not a positive integer, and another person's booking all answer 404 `booking_not_found`, the same answer.
4. An already cancelled booking answers 409 `booking_cancelled`. A booking whose slot start is at or before the clock's time answers 422 `slot_started` (the existing code). The cancelled check comes first.
5. The status change from confirmed to cancelled is made by one function that owns booking transitions and refuses every other; no other code sets a booking's status. The read, the checks, and the write run in one transaction.
6. The cancelled booking stays stored with its `cancelled_at`.
7. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Bookings" decisions bind this task. A later task (E03/S04/T02) adds waitlist promotion inside this same transaction, after the cancel is written.

### Change map

- **Responsibility.** `services/scheduling/booking.go`: `cancelBooking`, the one transition function, and the ownership rule. `services/scheduling/cancel.go` (new): `Service.Cancel`. `services/scheduling/errors.go`: `ErrBookingNotFound`, `ErrBookingCancelled`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/bookings.go`: find and cancel queries. `server/rest/bookings.go`: the route, `bookingIDFromPath`, `cancelled_at` in the response. `server/rest/problem.go`, `server/rest/router.go`.
- **Dependency.** No new edge.
- **Boundary.** The path value becomes `BookingID` in rest. Rows become `Booking` in the store.
- **Seam.** `POST /bookings/{booking_id}/cancel`.
- **Reuse.** `Booking`, `BookingID`, `BookingConfirmed`, `BookingCancelled`, `hasStarted`, `SlotStart`, `ErrSlotStarted`, `Store.InTransaction`, `Clock` (`services/scheduling/`); `bookingResponseFrom`, `formatInstant`, `callerFrom`, `requireSignedIn`, `writeJSON`, `WriteProblem` (`server/rest/`); booking row mapping in `repositories/scheduling/bookings.go`.

### Function plan

```go
// services/scheduling/cancel.go
func (s *Service) Cancel(ctx context.Context, caller accountsservice.AccountID, id BookingID) (Booking, error) {
	now := s.clock.Now()
	var cancelled Booking
	err := s.store.InTransaction(ctx, func(tx Tx) error {
		booking, err := s.ownedBooking(ctx, tx, caller, id)  // ErrBookingNotFound
		cancelled, err = cancelBooking(booking, now)          // ErrBookingCancelled, ErrSlotStarted
		return tx.SaveCancellation(ctx, cancelled)
	})
	return cancelled, err
}

// ownedBooking finds the booking and returns ErrBookingNotFound when it belongs to someone else; E03/S03/T02 reuses it.
func (s *Service) ownedBooking(ctx context.Context, tx Tx, caller accountsservice.AccountID, id BookingID) (Booking, error)
```

```go
// services/scheduling/booking.go
func isOwnedBy(booking Booking, caller accountsservice.AccountID) bool
// cancelBooking is the only function that changes a booking's status: confirmed and not started becomes cancelled at now.
func cancelBooking(booking Booking, now time.Time) (Booking, error)
// checkChangeable refuses a cancelled booking, then a started one; cancelBooking and reschedule both use it.
func checkChangeable(booking Booking, now time.Time) error
```

A `switch` on `BookingStatus` names both values, and its `default` returns an error.

```go
// services/scheduling/service.go, Tx gains:
FindBooking(ctx context.Context, id BookingID) (Booking, error) // ErrBookingNotFound
SaveCancellation(ctx context.Context, booking Booking) error     // writes status and cancelled_at for that id
```

```go
// server/rest/bookings.go
func cancelHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
func bookingIDFromPath(r *http.Request) (schedulingservice.BookingID, error) // not a positive integer -> ErrBookingNotFound
// bookingResponse gains CancelledAt *string `json:"cancelled_at,omitempty"`, set only for a cancelled booking.
```

`toAppError` maps `ErrBookingNotFound` to 404 `booking_not_found` and `ErrBookingCancelled` to 409 `booking_cancelled`.

### Rules

From the user, this session: "Only the owner cancels or reschedules, until the slot starts. Cancelled bookings stay as records." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply.
