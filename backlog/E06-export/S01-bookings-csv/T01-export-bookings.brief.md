# Brief: E06/S01/T01 Export bookings

Read `ARCHITECTURE.md` first (its Export default). Load the `coding-practices` skill and work from its coder card. This brief is the change map and the function plan: build it as given, and send back to the lead any planned function that cannot work as written. Write each test first and see it fail before its code; report that per Must.

## Must

1. `GET /v1/admin/bookings.csv?from=YYYY-MM-DD&to=YYYY-MM-DD` by the admin answers 200, `Content-Type: text/csv; charset=utf-8`, a `Content-Disposition` built with `mime.FormatMediaType("attachment", ...)` whose value `mime.ParseMediaType` reads back as disposition `attachment` with parameter `filename` equal to `bookings-<from>-<to>.csv` (the test parses it that way; quoting is whatever `FormatMediaType` emits), a header row `booking_id,room,slot_start,slot_end,email,status,created_at,cancelled_at`, and one row per booking whose slot starts on a local date from `from` to `to` inclusive in the configured zone, ordered by slot start then booking id. Instants are RFC 3339 through `formatInstant`; `cancelled_at` is empty for a confirmed booking; `status` is `confirmed` or `cancelled`.
   Test: `tests/export/export_positive_test.go`, bookings on the day before `from`, on `from` at its first open hour, on `to` at its last, and the day after `to`, plus one cancelled, read back with `encoding/csv`, observing exactly the in range rows, their order, and every cell. Missing: 404.
2. Confirmed and cancelled bookings appear; waitlist entries never do (a full slot with a waiter exports only its bookings).
   Test: positive file. Missing: n/a for the waitlist row unless the query joins entries; the cancelled row is checked in Must 1.
3. `room_id` limits the rows to that room; a deleted room is allowed and its bookings carry its name.
   Test: positive file: two rooms, filter one; delete a room after its bookings' slots have passed (test clock moved), export it by id. Missing: rows of both rooms, or 404 for the deleted room.
4. A room name or email starting with `=`, `+`, `-`, `@`, a tab, or a carriage return reads back with a single quote prepended; a name holding a comma, a double quote, and a line break reads back unchanged through `encoding/csv`.
   Test: positive file, a room named `=HYPERLINK("x")` and one named `a, "b"` plus a newline, and an account `+1@example.com` (valid as an address); and `server/rest/csv_cells_test.go` beside the code, a table over each leading character, an empty cell, and an ordinary cell.
5. Refused: a member, 403 `admin_only`; no token, 401; `from` or `to` missing or not a calendar date, `to` before `from`, or the two more than 366 days apart, 422 `validation_failed` naming the parameter; a `room_id` that is not a positive integer or names no room, 404 `room_not_found`.
   Test: `tests/export/export_negative_test.go`, one table. Missing: 200.
6. A range with no bookings answers the header row alone. The export streams: rows are written as they are read, and emails are looked up in batches of at most 500 bookings, never one query per row.
   Test: positive file for the empty range; report the batching code for the second part.
7. A failure after the header has been written cuts the response (no problem body can follow a started CSV) and is logged.
   Test: none through a route can cause it; report the line.
8. `go build ./...`, `go vet ./...`, `bin/golangci-lint run ./...`, and `go test -race ./...` pass.

## Context

You are `repo-implementer`, the only specialist; you own the whole repository and its git index. Do not edit `backlog/` or `ARCHITECTURE.md`. Do not commit until the lead accepts the task.

### Change map

Responsibility: `services/booking/export.go`: `ExportFilter`, `ExportRow`, `ExportBookings`, the range rule. `repositories/booking/export.go`: the streaming query. `server/rest/export.go`: the route, query parsing, the CSV writing. `server/rest/csv_cells.go`: `neutralizeFormula`.

Dependency, Boundary: none new. `booking.ExportRow` -> CSV cells (rest converts; the formula rule lives at that boundary, as `ARCHITECTURE.md` says).

Seam: the route through `testapp.New`; `neutralizeFormula` beside its code.

Reuse: `requireAdmin`, `LocalDate` and the date parsing from the day view (call it, do not write a second parser), `EmailDirectory.EmailsOf`, `FindRoom` (live or deleted), `SlotAt`, `formatInstant`, `signedIn`, `writeProblem`, the harness. Library: `encoding/csv.Writer` with `Flush` and `Error`, `mime.FormatMediaType`, `net/url` query values.

### Function plan

Top, `Service.ExportBookings(ctx, caller, request ExportRequest) error`: `requireAdmin`; `checkExportRange(request.Filter.From, request.Filter.To)`; when `request.Filter.RoomID` is set, look the room up live or deleted (absent: `ErrRoomNotFound`; only `FindLiveRoom` exists today, so add a store method that ignores `deleted_at`); `from, to := local midnight of From, local midnight of the day after To`; `store.EachBookingForExport(ctx, ExportWindow{From: from, To: to, RoomID: request.Filter.RoomID}, batch)` delivering rows in batches of `exportBatchSize = 500`; per batch `s.emails.EmailsOf(ids)`, then `request.Emit` each row with its email.

- `type ExportRequest struct { Filter ExportFilter; Emit func(ExportRow) error }`; `type ExportFilter struct { From, To LocalDate; RoomID RoomID }` (zero `RoomID` means every room; ids start at 1); `type ExportWindow struct { From, To time.Time; RoomID RoomID }`; `type ExportRow struct { BookingID BookingID; UserID accounts.UserID; RoomName string; Slot Slot; Email accounts.Email; Status BookingStatus; CreatedAt, CancelledAt time.Time }`.
- `const maxExportDays = 366`; `func checkExportRange(from, to LocalDate) error`: `to` before `from` is a field error on `to`; more than `maxExportDays` days apart is a field error on `to`.
- `Store` gains `EachBookingForExport(ctx, window ExportWindow, each func([]ExportRow) error) error` (rows without email, `slot_start` in `[from, to)`, ordered by `slot_start, id`, joined to `rooms` whatever its state).
- rest: `exportBookings` handler parses the query (missing or bad dates are field errors named `from` or `to`), calls the service with an `emit` that writes one CSV record of neutralized cells; errors before the first write go through `writeProblem`; after it, log and `panic(http.ErrAbortHandler)`.
- `func neutralizeFormula(cell string) string`.

Quoted from the user: "Export is admin only, filtered by date range and room, cancelled bookings included, waitlist entries not. Columns: booking id, room, slot start, slot end, email, status, created at, cancelled at. Guard against formula injection."

Quoted from the user's global instructions (`~/.claude-kokage/CLAUDE.md`): "No dashes as punctuation, anywhere: chat replies and artifacts alike." and "A test file ... holds one behavior area with every case of it: positive cases in one file, negative cases in a sibling file, and never one file per case."

## Report

Answer each Must by number: the test name, its result, and the failing run before its code; the lines for Musts 6 and 7. List the files created or changed. Give the final output of the commands in Must 8.
