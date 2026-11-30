# Brief: E04/S01/T01 Export bookings as CSV

## Must

1. `GET /admin/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` by the admin answers 200 with `Content-Type: text/csv; charset=utf-8`. The body is CSV written by `encoding/csv`: the header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, then one row per booking, confirmed or cancelled, whose slot start falls from the start of local date `from` up to the end of local date `to`, both inclusive, ordered by slot start then booking id.
2. With `room_id=<id>` only that room's bookings appear. Rooms deleted after the bookings were made are included, with and without `room_id`. Waitlist entries never appear.
3. `room` is the room's name, `email` the booker's email. `slot_start`, `slot_end`, `created_at`, `cancelled_at` are RFC 3339 in the system zone. A confirmed booking has an empty `cancelled_at` cell. `status` is `confirmed` or `cancelled`.
4. Every cell whose first character is `=`, `+`, `-`, `@`, a tab, or a carriage return is written with a `'` before it.
5. Checks, in this order: the admin check (401 without a token, 403 `admin_only` for a person); `from` or `to` missing or not a calendar date: 400 `invalid_date`, through `localDateFromQuery`; `room_id` present but not a positive integer: 404 `room_not_found`; `from` after `to`, or `to` more than 366 days after `from`: 422 `invalid_date_range`; `room_id` naming no room, deleted or not: 404 `room_not_found`.
6. The response body is written row by row through a `csv.Writer` on the `http.ResponseWriter`, flushed every 500 rows and at the end. A write error after the status is sent is logged with the request id and ends the response; a failure before any byte is written answers as a problem.
7. The bookings and room names are read in one transaction. The booker emails come from `AccountDirectory.EmailsByID` after that transaction ends. An account id with no email is an error, not a blank cell.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...` pass. One signed commit holds the task.

## Context

You are `roombooking-implementer`, the only specialist; you own the whole repository and every commit. The lead owns `backlog/`: do not edit it. `ARCHITECTURE.md` "Export" decisions bind this task. CSV encoding belongs to `server/rest`; export rows and the range rule belong to `services/scheduling`.

### Change map

- **Responsibility.** `services/scheduling/export.go` (new): `ExportRequest`, `ExportRow`, `Service.ExportBookings`, the range rule. `services/scheduling/errors.go`: `ErrInvalidDateRange`. `services/scheduling/service.go`: `Tx` grows. `repositories/scheduling/bookings.go`: the export query. `repositories/scheduling/store.go`: whether a room exists in any status. `server/rest/export.go` (new): the handler, query parsing, CSV writing, the formula guard. `server/rest/problem.go`, `server/rest/router.go`.
- **Dependency.** No new edge. `scheduling -> accounts` is used through the existing `AccountDirectory` port.
- **Boundary.** Query values become `ExportRequest` in `server/rest`. Local dates become UTC instants through `Grid.DayBounds`. Rows become CSV cells in `server/rest`.
- **Seam.** `GET /admin/bookings.csv`.
- **Reuse.** `LocalDate`, `Grid.DayBounds`, `Booking`, `BookingWithRoom`, `bookerIDs`, `AccountDirectory`, `Store.InTransaction`, `ErrRoomNotFound` (`services/scheduling/`); `scanBookingRecord`, `storedBooking` (`repositories/scheduling/`); `localDateFromQuery`, `formatInstant`, `requireSignedIn`, `requireAdmin`, `WriteProblem`, `loggerFrom`, `requestIDFrom` (`server/rest/`); `encoding/csv`.

### Function plan

```go
// services/scheduling/export.go
type ExportRequest struct {
	From   LocalDate
	To     LocalDate
	RoomID *RoomID // nil exports every room
}
type ExportRow struct {
	Booking  Booking
	RoomName RoomName
	Email    accountsservice.Email
}
const maxExportRangeDays = 366

func (s *Service) ExportBookings(ctx context.Context, request ExportRequest) ([]ExportRow, error) {
	err := checkExportRange(request.From, request.To)                       // ErrInvalidDateRange
	from, _ := s.grid.DayBounds(request.From)
	_, to := s.grid.DayBounds(request.To)
	var bookings []BookingWithRoom
	err = s.store.InTransaction(ctx, func(tx Tx) error {
		err := checkExportRoom(ctx, tx, request.RoomID)                     // ErrRoomNotFound
		bookings, err = tx.BookingsForExport(ctx, from, to, request.RoomID)
		return err
	})
	return s.exportRowsWithEmails(ctx, bookings)
}

func checkExportRange(from, to LocalDate) error
func checkExportRoom(ctx context.Context, tx Tx, room *RoomID) error // nil passes; tx.RoomExists false gives ErrRoomNotFound
func (s *Service) exportRowsWithEmails(ctx context.Context, bookings []BookingWithRoom) ([]ExportRow, error)
```

```go
// services/scheduling/service.go, Tx gains:
RoomExists(ctx context.Context, id RoomID) (bool, error)                                           // any status
BookingsForExport(ctx context.Context, from, to time.Time, room *RoomID) ([]BookingWithRoom, error) // slot_start >= from and < to, every status, ordered by slot_start then id
```

```go
// server/rest/export.go
const exportFlushRows = 500
func exportBookingsHandler(service *schedulingservice.Service, location *time.Location) http.HandlerFunc
func exportRequestFrom(r *http.Request) (schedulingservice.ExportRequest, error)
func writeExportCSV(w http.ResponseWriter, rows []schedulingservice.ExportRow, location *time.Location) error
func exportRecord(row schedulingservice.ExportRow, location *time.Location) []string
func neutralizeFormula(cell string) string
```

`toAppError` maps `ErrInvalidDateRange` to `ProblemCodeInvalidDateRange` (422), with a detail saying `from` must not be after `to` and the range is at most 366 days. The route is `GET /admin/bookings.csv` behind `requireSignedIn` and `requireAdmin`.

### Rules

From the user, this session: "Export is admin only, filtered by date range and room, cancelled bookings included, waitlist entries not. Columns: booking id, room, slot start, slot end, email, status, created at, cancelled at. Guard against formula injection." "Never run a docker command here." "Git: init on main, signed commits, no push." Lint with `bin/golangci-lint`, never `~/go/bin/golangci-lint`.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." "When searching from a shell, use ripgrep: `rg`, and `rg --files` in place of `find`." "A file over 1000 lines is full, tests included."

Write no tests: the user approved none. Work from the coder card of `meganeko-ai-workflows:coding-practices`, loaded before your first edit; load `meganeko-ai-workflows:git-command` before the commit.

## Report

Answer each Must by number, with the requests you ran and what came back, including a CSV body with a cancelled booking, a deleted room, and a room or email cell that starts with `=`. For each What Breaks line under "A Server That Accepts Requests" and "A Store", name the function that handles it, or say why it does not apply. Name any departure from the function plan.
