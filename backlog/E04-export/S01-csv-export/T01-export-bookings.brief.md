# Brief: E04/S01/T01 Export bookings as CSV

## Must

1. `GET /admin/exports/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` by the admin answers 200 with `Content-Type: text/csv; charset=utf-8` and `Content-Disposition: attachment; filename="bookings-<from>-<to>.csv"` (built with `mime.FormatMediaType`). The body is a header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, then one row per booking, confirmed or cancelled, whose slot start falls on a local date from `from` to `to` inclusive in the system zone. No waitlist entry appears. A range with no bookings gives the header row only.
2. `room` is the room's name, `email` the booker's email, `status` `confirmed` or `cancelled`. `slot_start`, `slot_end`, `created_at`, `cancelled_at` are RFC 3339 in the system zone; `cancelled_at` is empty for a confirmed booking. Rows are ordered by slot start, then room name, then created at, then booking id.
3. The optional `room_id` narrows the rows to one room; a deleted room is accepted and its bookings exported. A positive id never used, or a non positive one, answers 404 `room_not_found`; a non integer is 400 `invalid_field` with field `room_id`.
4. Any cell starting with `=`, `+`, `-`, `@`, tab or carriage return gets a leading `'`. Values with commas, double quotes or newlines are quoted by `encoding/csv` and read back as the same value. Shown with a room named `=SUM(A1)` (created through the API) and a room name with a comma, a quote and a newline if the room rules accept it, else a comma and a quote; read back with a CSV parser.
5. Order of checks: `from` or `to` missing or not a real `YYYY-MM-DD` date 400 `invalid_field` naming the field; `room_id` not an integer 400 `invalid_field` `room_id`; then a signed in non admin 403 `forbidden` (no token 401); then `from` after `to` 400 `invalid_field` with field `to`; more than 366 days inclusive 422 `export_range_too_long`; then the room 404.
6. The response streams: bookings are read and written one local day at a time, with the emails of that day's bookers fetched through `accounts.Service.EmailsOf`, so memory does not grow with the range. Every check of Must 5 runs before the first byte is written. A failure after the first byte is logged with its cause and ends the response so that the client sees an incomplete transfer, never a file that looks whole.
7. The range rules (order, 366 days) are compute functions in `services/scheduling` with the limit a named constant; the formula guard is one function in `server/rest`, applied to every cell.
8. A fall back day in the range exports its bookings at both 02:00 offsets: with Europe/Berlin and a scratch entry in the ignored `bin/scratch` folder (deleted afterwards) whose scheduling clock is fixed at 2027-10-30, book `2027-10-31T02:00:00+02:00` and `2027-10-31T02:00:00+01:00` in a room open 0 to 24, then export `from=2027-10-31&to=2027-10-31`; both rows appear in slot order.
9. `/admin/exports/bookings.csv` answers 405 with `Allow: GET, HEAD` for other methods.
10. One signed commit on `main` following the `meganeko-ai-workflows:git-command` skill, with no Co-Authored-By line. Do not push.

## Context

You are `repo-implementer`, owner of the whole repository except `backlog/` and `~/go/bin/`. Read `ARCHITECTURE.md` (Boundaries: CSV export; Defaults: Export, Errors). No tests: the user asked for none.

Quoted from the user: "Export is admin only, filtered by date range and room, cancelled bookings included, waitlist entries not. Columns: booking id, room, slot start, slot end, email, status, created at, cancelled at. Guard against formula injection." "The day view and the CSV use it [the system time zone]." From the user's global CLAUDE.md: "No dashes as punctuation, anywhere: chat replies and artifacts alike."

### Change map

- **Responsibility.** `services/scheduling/export.go` (new): the export filter, the range rules, the export rows day by day. `repositories/scheduling`: bookings of a day in any status with room names of any room state, and a room lookup that includes deleted rooms. `server/rest/export.go` (new): query parsing, the CSV encoding, the formula guard, the headers. `problems.go`: one code.
- **Dependency.** No new edge. scheduling uses its `AccountDirectory` for emails.
- **Boundary.** Query text to `scheduling.ExportFilter` in rest; `ExportRow` to CSV text in rest.
- **Seam.** `GET /admin/exports/bookings.csv` on the running binary.
- **Reuse.** `Date`, `dayBounds` (`services/scheduling/day.go`), `requireAdmin`, `AccountDirectory`, `InvalidInputError`, `FieldProblem` (`services/scheduling`), `Booking`, `StoredSlotStart`, `scanBooking` (`repositories/scheduling/bookings.go`), `parseDate`, `formatDate` (`server/rest/days.go`), `formatTimestamp` (`server/rest/timestamps.go`), `authenticated`, `allowedMethods`, `toAppError`. Library: `encoding/csv`, `mime.FormatMediaType`, `net/http.ResponseController` or `http.ErrAbortHandler` for ending a broken stream.

### Function plan

```go
// services/scheduling/export.go
const maxExportDays = 366
type ExportFilter struct{ From, To Date; Room *RoomID }
type ExportRow struct {
	BookingID   BookingID
	RoomName    RoomName
	Slot        SlotStart
	Email       accounts.Email
	Status      BookingStatus
	CreatedAt   time.Time
	CancelledAt time.Time   // zero unless cancelled
}
func exportDays(from, to Date) ([]Date, error)
//   from after to -> InvalidInputError field "to"; count > maxExportDays -> ErrExportRangeTooLong
func (s *Service) ExportBookings(ctx context.Context, caller accounts.Caller, filter ExportFilter, emit func(ExportRow) error) error
//   requireAdmin(caller); days := exportDays(filter.From, filter.To)
//   filter.Room != nil: s.store.RoomEverExisted(ctx, *filter.Room) false -> ErrRoomNotFound
//   for each day: start, end := dayBounds(day, s.location)
//     bookings := s.store.BookingsBetween(ctx, filter.Room, start, end)   // any status, ordered slot_start, room name_key, created_at, id
//     emails := s.accounts.EmailsOf(ctx, distinct account ids)
//     for each booking: emit(toExportRow(booking, emails))
func toExportRow(booking Booking, emails map[accounts.AccountID]accounts.Email) ExportRow
// errors.go: ErrExportRangeTooLong
// Store gains RoomEverExisted(ctx, id RoomID) (bool, error), BookingsBetween(ctx, room *RoomID, start, end time.Time) ([]Booking, error)

// server/rest/days.go: parseDate(raw, field string) (scheduling.Date, error); the day view passes "date"

// server/rest/export.go
func parseExportFilter(query url.Values) (scheduling.ExportFilter, error)
func neutralizeFormula(cell string) string
func exportRecord(row scheduling.ExportRow, location *time.Location) []string   // every cell through neutralizeFormula
func exportFilename(filter scheduling.ExportFilter) string
func handleExportBookings(service *scheduling.Service, location *time.Location, logger *slog.Logger) callerHandler
//   filter := parseExportFilter -> 400
//   the headers and the CSV header row are written on the first emitted row, or after ExportBookings returns nil with no rows;
//   an error before that is the problem response; an error after it is logged and the stream is aborted
```

A planned function that cannot work as written comes back to the lead unchanged, with the reason.

## Report

Each Must by number with the request and what came back: the headers and body of an export with confirmed and cancelled bookings in two rooms (one deleted), the room filter, the formula and quoting rows read back by a CSV parser, each refusal in order, the empty range, how the stream failure was shown (for example an injected failure in a scratch build, deleted afterwards), the DST answer, the 405 header. The commit hash.
