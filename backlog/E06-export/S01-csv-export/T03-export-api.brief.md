# Brief: E06/S01/T03 Export API

## Must

1. `GET /v1/admin/bookings/export?from=&to=&room_id=` by the admin is 200 with `Content-Type: text/csv; charset=utf-8` and `Content-Disposition: attachment; filename="bookings_<from>_<to>.csv"`, the dates as `YYYY-MM-DD`; by a member it is 403; with no token 401.
   Test: admin, member, and anonymous requests for 2026-01-01 to 2026-01-31; the admin's disposition header equals `attachment; filename="bookings_2026-01-01_2026-01-31.csv"` and `mime.ParseMediaType` reads that file name back.
   Missing: 404 for an unregistered route.
2. The body's first row is `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, then one row per booking whose slot starts in the local date range, inclusive, confirmed and cancelled, no waiting entries, in the service's order.
   Test: on a rig clock before the slots, bookings in two rooms on the first and last day of the range and one the day after, one cancelled, one waiting entry; parsed with `encoding/csv`, the rows are exactly the in range bookings in the stated order, the cancelled one with status `cancelled`.
3. `room_id` limits the rows to one room, a deleted one included; an unknown room is 404 `room_not_found` and no CSV is written. An absent or empty `room_id` means every room.
   Test: filter on a deleted room with past bookings; filter on an unknown ID.
4. Missing `from` or `to`, a date that does not parse, `to` before `from`, or more than 366 days apart is 422 problem+json with the field named: `from`/`required`, `to`/`required`, `<param>`/`invalid_date`, `to`/`before_from`, `to`/`range_too_long`.
   Test: one row per case, observing status, `code`, and the `errors` list.
5. Every cell passes through one guard: a value starting with `=`, `+`, `-`, `@`, a tab, or a carriage return gets a leading `'`; every other value is unchanged. A value with commas, quotes, or newlines reads back unchanged through `encoding/csv`.
   Test: a table test of the guard over all six leading characters, a plain value, and the empty value. Over HTTP: a room named `=SUM(A1)` comes out `'=SUM(A1)`; a room named `Board, "A"` followed by a newline and `B` reads back unchanged; a member email starting with `+`, `-`, or `=` if the email rule accepts it comes out with the `'` (rows the rule refuses are named in the report, covered by the guard's table test).
6. Times are RFC 3339 in the system zone; `cancelled_at` is empty for a confirmed booking.
   Test: in `Europe/Berlin`, bookings in both 02:00 slots of 2026-10-25 show `slot_start` `2026-10-25T02:00:00+02:00` and `2026-10-25T02:00:00+01:00`, each `slot_end` one hour of elapsed time later; a cancelled booking shows its `cancelled_at`; a confirmed one shows an empty cell.
7. A failure after the first row is written cuts the response: the handler logs the cause at error level and aborts with `http.ErrAbortHandler`, so the client never sees a clean end of body. `recoverPanic` lets `http.ErrAbortHandler` through without its "handler panicked" record. A failure before any row is written (range, room, the first page) is answered as problem+json.
   Test: `httptest.NewServer` with the rest handler wired to a `booking.Service` whose store wraps the real one and fails the second `ExportPage` call, over 501 bookings: the client reads the header and 500 rows, then a read error that is not `io.EOF`; the log holds the cause and no "handler panicked" record. A store failing the first call gives a 503 or 500 problem, per the existing mapping of that error.
   Missing: the body ends cleanly after 500 rows.
8. A write error to the client (the client gone) stops the export, logged at warn level with the error.
   Test: the client closes the body after the header row over 501 bookings; the handler returns and the log has the warn record, under a 10 s limit.
9. An export of 100,000 bookings streams without holding them all in memory.
   Test: 100,000 bookings seeded by direct inserts in one transaction; read through `httptest.NewServer` with a CSV reader; after `runtime.GC`, sample `runtime.MemStats.HeapAlloc` every 10,000 rows; the highest sample minus the sample taken before the request stays under 16 MiB, and 100,000 rows arrive.
   Missing: rows buffered before writing push the samples above the bound.
10. `go build ./...`, `bin/golangci-lint run ./...`, `go test -race ./...` pass. Commit as one signed commit, Conventional Commits subject, staging only this task's files.

## Context

You are `repo-implementer`, the only specialist, owning every file outside `backlog/`. `ARCHITECTURE.md` (Export): "Columns, with a header row: `booking_id, room, slot_start, slot_end, email, status, created_at, cancelled_at`. Times are RFC 3339 in the system zone; `cancelled_at` is empty for a confirmed booking." "Formula injection: a cell that starts with `=`, `+`, `-`, `@`, a tab, or a carriage return gets a leading `'`." "Served as `text/csv; charset=utf-8` with `Content-Disposition: attachment; filename="bookings_<from>_<to>.csv"`. A failure after the first row is written cuts the response." The service (`booking.Service.ExportBookings`, `ExportQuery`, `ExportRow`, `LocalDate.String`) and the store are built by E06/S01/T01 and T02.

Change map:
- Responsibility: `server/rest/export.go`, new: the route, the query parsing, the headers, the CSV writing, and the cell guard. `middleware.go`: `recoverPanic`'s pass through of `http.ErrAbortHandler`. `handler.go`: `registerExportRoutes`.
- Dependency: none new (`rest -> booking`, `rest -> accounts`).
- Boundary: rest converts `ExportRow` to CSV cells; the service never sees CSV.
- Seam: `rest.NewHandler` through `httptest`, wired as the rooms rig is; the guard by table test.
- Reuse: the `admin` route wrapper used in `rooms.go`; `rangeParams` and `optionalDateParam` (`bookings.go`) for `from` and `to`; `WriteProblem` and `toAppError` for errors before the first row; `formatInstant` (`json.go`); `encoding/csv`; `mime.FormatMediaType` or a constant format with the dates from `LocalDate.String`, whichever gives the exact header in Must 1; the rooms rig, `newRoomsRigAt`, `createdRoomID`, `mustBook`, `mustJoinWaitlist`, `deleteRoomRecorder`, `memberWithEmail`, `decodeProblem`, `decodeLogLines`.

Function plan, in fill order:

```go
func exportBookings(deps Dependencies) apiHandler {
	return func(w http.ResponseWriter, r *http.Request) error {
		query, err := exportQuery(r.URL.Query())
		if err != nil {
			return err
		}
		rows, err := deps.Booking.ExportBookings(r.Context(), query)
		if err != nil {
			return err
		}
		return streamExport(w, r, deps, query, rows)
	}
}
```

- `exportQuery(values url.Values) (booking.ExportQuery, error)`: `rangeParams`, then `room_id`.
- `streamExport(w http.ResponseWriter, r *http.Request, deps Dependencies, query booking.ExportQuery, rows iter.Seq2[booking.ExportRow, error]) error`: takes the sequence's first item before writing anything (`iter.Pull2`); an error there is returned, so it is answered as a problem with no export headers set. Otherwise it sets the headers, writes the header row, then each row's cells through `exportCells`; a later sequence error logs and aborts (Must 7); a write error logs and returns nil (Must 8). An empty range writes the header row alone.
- `setExportHeaders(header http.Header, query booking.ExportQuery)`.
- `exportCells(row booking.ExportRow, location *time.Location) []string`.
- `guardCell(value string) string`.

Tests: `server/rest/export_positive_test.go`, `export_negative_test.go`, and a helpers file for the seeding and the failing store wrapper.

From the user's global `CLAUDE.md`: "No dashes as punctuation, anywhere: chat replies and artifacts alike." And: "`grep`, `egrep`, `fgrep`, `find`, and `findstr` are denied in settings and refused if called, including inside a pipe." The user's words: "Git: init on main, signed commits, no push."

## Report

Answer each Must by number with the test name and its result, or the command and its output. Give the commit hash and the output of `git verify-commit HEAD`.
