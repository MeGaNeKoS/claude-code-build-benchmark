# Delivery backlog

Implementation starts after approval of these drafts. Deliver the tasks in number order on `main` with one signed commit per completed task. Keep one task active. No push, Docker, tests or test files.

Each task covers a caller path from HTTP through the rule and its real storage where applicable. Before editing, name the functions, callers, types and error paths in execution order. Build one function at a time. Run the focused lint and build checks the change touches, then demonstrate the criteria with the built binary and SQLite. Record the request or command and the observed result. Use disposable local data and the system clock as it is. For a failure that the normal entry cannot induce on the real program, record it as unverified and name the function that handles it. Fix the cause of each failed run and run the affected criterion again before signing.

## 01. Start, serve and stop

**Dependencies** None.

**Scope** Bootstrap the module with the installed Go 1.22.5 and automatic toolchain download. Declare Go 1.26 and pin Go 1.26.11. Use only the standard library, `modernc.org/sqlite` and Goose v3 as direct app dependencies. Install a separate pinned golangci-lint built with Go 1.26.11 into the ignored repository `bin/` and run it from there. Leave `~/go/bin` untouched. Wire configuration, SQLite, migrations, loopback listener, liveness, readiness, request limits, timeouts, request logs, problem responses, panic recovery and graceful shutdown.

**Run** Print the effective Go version and the repository linter build version. Build and start the binary with a new local database. Call liveness and readiness, restart against the same database, then try an invalid config, a different zone against the pinned database and an unusable database path. Observe startup failure before the listener opens in each failed startup. Request an unknown route and unsupported method, and send oversized and slow input. Observe a bounded refusal or disconnect and redacted logs. In a host that supports both signals, send an interrupt on one run and SIGTERM on another. Show that the listener stops, in flight work drains within the deadline or is cut off and the database can reopen.

## 02. Create member accounts

**Dependencies** 01.

**Scope** Deliver signup and stored password derivation. Limit concurrent hashing outside SQLite write transactions. Normalize email and enforce the member role and uniqueness.

**Run** Sign up a member with a 12 code point password containing Unicode and spaces. Send a second signup with the same normalized email and observe `409`. Try 11 and 129 code points and an invalid email, and observe field errors with `400`. Race two signups for another normalized email and observe one stored account, one `201` and one `409`. Inspect only credential metadata and field lengths in the disposable database to verify the algorithm, rounds, salt size and absence of plaintext.

## 03. Sign in, sign out and provision the admin

**Dependencies** 02.

**Scope** Deliver database backed bearer sessions and the admin seed and rotation path. Apply the persistent per email rolling sign in limit to known and unknown addresses. Recheck failures in the final transaction after hashing.

**Run** Sign in with the original password and show that altered whitespace fails. Inspect only session digest length and expiry, then use two sessions and sign out of one. Observe `401` for that token and continued access with the other. Use an expired session row in a disposable database and observe `401` at the expiry boundary or after it. Compare unknown and wrong password response shapes. Send five failures for a normalized email, restart, then retry with correct credentials and observe `429` and `Retry-After`. Repeat against an unknown address and race attempts near the fifth failure. Show that a success does not clear failures and that entries aged out in the disposable database no longer block. Start again with a changed admin password and observe revocation of old admin tokens, rejection of the old password and access with the new password. Try a conflicting admin email and a member collision on separate starts, and observe startup failures.

## 04. Manage rooms and view daily slots

**Dependencies** 03.

**Scope** Deliver admin room creation, edits and soft deletion with capacity and opening range validation. Deliver signed in room listing, room detail with weekly hours and day reads for any local date with an optional room filter. The booking and waitlist tasks add booked slot retention and occupied room edit and deletion rules when these records exist.

**Run** Create a room with split opening ranges. List rooms and read that room's weekly hours as a member. Read a day with and without the room filter. Try overlapping hours, endpoints outside 0 through 24, zero capacity, a duplicate active name and a member write. Observe `400`, `409` or `403` as specified. Edit the schedule, delete an empty room, then reuse its name. Read a date more than 30 days ahead. With Sunday opening ranges covering the transitions, read `2024-03-10` and `2024-11-03` in `America/New_York` and observe the missing hour and the two distinct offsets for the repeated hour. Use a separate disposable database in `Australia/Lord_Howe` and read `2024-10-06` to show that partial slots are omitted and the remaining slots last one elapsed hour.

## 05. Book and cancel

**Dependencies** 04.

**Scope** Deliver booking creation, owner cancellation, personal history, slot counts and admin booking details. Enforce capacity and one confirmed booking per account and instant. Protect future confirmed bookings from room changes or deletion and retain elapsed booked slots.

**Run** Fill a room and observe the next request return `409`. Race two callers for the last seat and one member across two rooms at the same instant. Observe one winner for each race and counts that stay within capacity. Book an open slot on day 30 and observe refusal for day 31, a past start, the exact current boundary when reachable and a closed slot. Compare member day counts with admin counts and booking IDs and emails. Attempt cancellation as another member and as the admin, then cancel as owner and observe the retained cancelled row in personal history. Try conflicting capacity, schedule and deletion changes. Observe refusal details with the affected slot, occupancy and proposed change, and intact room and booking state after each. Seed a booking on a past date in the disposable database, then edit and delete the room and show the past slot remains in the day view with and without the room filter. Show the same booking in personal history. Hold a separate real SQLite write transaction past the busy timeout, attempt a write and observe `503` with no partial row.

## 06. Reschedule a booking

**Dependencies** 05.

**Scope** Move the owner's confirmed booking in place to an available future slot. Keep the ID and creation time across rooms. Reject unchanged, started, full and conflicting moves.

**Run** Move to another room and verify the same ID and creation time and the two new slot counts. Try a full destination, another booking at the destination instant, the same destination, a started booking and a move by a different caller. Observe the expected refusal and unchanged booking and counts after every failed operation. Race two moves into one free seat and observe exactly one commit and retention of the other original booking. Repeat reads after restart to show committed state and refused changes left no partial writes.

## 07. Wait and promote

**Dependencies** 06.

**Scope** Deliver join, own list and withdrawal. Use the same in transaction FIFO promotion for cancellation, rescheduling and capacity increases. Drop closed, deleted, expired and conflicting entries as defined in the architecture.

**Run** Fill two rooms at the same instant. Join both queues as one member, then verify that the own list omits position. Attempt a duplicate, joining a slot with space, joining while holding the hour and withdrawing another member's entry. Observe refusals. Withdraw an owned entry and show its removal. Queue several users, give the first user a conflicting booking after entry, then free a seat and show the first eligible user promoted in personal history and the conflict removed. Exercise cancellation, rescheduling and raising capacity separately and compare counts and FIFO order. Seed stale queued rows without future confirmed bookings in a disposable database. Close one affected slot and delete another affected room, then observe that both queues disappear. Seed an expired row and show it is absent from the list and ineligible for promotion. If the exact start is reachable on the wall clock, show the boundary there too.

## 08. Export bookings

**Dependencies** 07.

**Scope** Deliver admin CSV for an inclusive local date range with an optional room filter. Stream confirmed and cancelled rows in slot start and booking ID order. Use the current room name and protect spreadsheet cells.

**Run** Export records at both date edges, a cancelled row, a fold pair and a renamed or deleted room. Include names with commas, quotes, a newline and a formula prefix hidden after whitespace. Parse the result with a CSV reader and verify the exact headings, escaping, guard, offsets, sorting, cancellation cells and exclusion of queues. Compare filtered and unfiltered output. Omit or reverse dates and try as a member, and observe `400` and `403`. Disconnect a real streaming client and observe that the response terminates and the next request succeeds. If a storage error after output starts cannot be induced through the normal program, report that path as unverified.

## 09. Deliver the operator guide and HTTP reference

**Dependencies** 08.

**Scope** Deliver `OPERATOR.md` with the required configuration, loopback and TLS proxy setup, service account and local database permissions, build and toolchain steps, migration and admin seed startup, password rotation, health probes, logs and shutdown. Deliver `HTTP.md` with the routes below, their permissions, exact fields and headers, statuses, date and offset rules, examples and the problem code catalog. Include operator commands and requests using disposable data.

**Run** Follow the guide with a fresh database on the target host and call the HTTP examples for a member and the admin. Observe successful startup, operational probes, an auth refusal, a validation refusal, a capacity conflict, CSV delivery and graceful stop. Confirm the guide's restart and admin rotation steps with the same database.

## HTTP contract

Prefix all paths in the route table with `/v1` except the two probe paths.

| Method and path | Who can call | Successful response |
| --- | --- | --- |
| `GET /healthz` | Anyone | `200` live |
| `GET /readyz` | Anyone | `200` ready |
| `POST /signup` | Anyone | `201` member |
| `POST /signin` | Anyone | `200` bearer token and expiry |
| `POST /signout` | Signed in | `204` |
| `GET /rooms` | Signed in | `200` active rooms |
| `GET /rooms/{room_id}` | Signed in | `200` active room with weekly hours |
| `POST /rooms` | Admin | `201` room |
| `PUT /rooms/{room_id}` | Admin | `200` room with replacement name, capacity and weekly ranges |
| `DELETE /rooms/{room_id}` | Admin | `204` |
| `GET /day?date={date}` | Signed in | `200` any local day with rooms, slots and counts, with optional `room_id` |
| `POST /bookings` | Signed in | `201` booking for room and start |
| `GET /bookings` | Signed in | `200` own confirmed and cancelled bookings |
| `PUT /bookings/{booking_id}/slot` | Booking owner | `200` booking with replacement room and start |
| `DELETE /bookings/{booking_id}` | Booking owner | `204` with the cancelled row retained |
| `POST /waitlist` | Signed in | `201` entry for room and start |
| `GET /waitlist` | Signed in | `200` own unexpired entries without position |
| `DELETE /waitlist/{entry_id}` | Entry owner | `204` |
| `GET /exports/bookings.csv?from={date}&to={date}` | Admin | `200` CSV, with optional `room_id` |

Use local dates in `YYYY-MM-DD` form. Use RFC 3339 offset timestamps for slots and absolute instant matching. Use `Cache-Control: no-store` on responses carrying account or reservation data. Use an explicit bearer challenge for `401`, `Allow` on `405`, and `Retry-After` only where a caller can determine when the sign in block ends. Unknown routes, methods and bounded request refusals use the same problem formatter where a response can still be written.

| Status | Stable problem codes and example details |
| --- | --- |
| `400` | `request_invalid`. Set capacity to a positive integer. Enter both export dates and set the end date on or after the start. |
| `401` | `invalid_credentials`, `authorization_required`, `authorization_invalid`. Sign in with a valid email and password or send a valid bearer token as appropriate. |
| `403` | `permission_required`. This operation requires the booking owner or the admin role as applicable. |
| `404` | `not_found`. Select an existing room or resource. |
| `405` | `method_not_allowed`. Use a method listed in the `Allow` header. |
| `409` | `email_in_use`, `room_name_in_use`, `slot_full`, `slot_unavailable`, `booking_started`, `booking_already_cancelled`, `booking_overlap`, `booking_unchanged`, `room_has_future_bookings`, `room_change_strands_bookings`, `waitlist_already_joined`, `slot_has_space`. Choose another start for a booking overlap. Cancel or move affected future bookings before deleting their room. |
| `413` | `request_too_large`. Send a smaller JSON body. |
| `429` | `rate_limited`. Try again after the number of seconds in `Retry-After`. |
| `500` | `internal_error`. Refer to the request ID when reporting the failure. |
| `503` | `storage_unavailable`, `not_ready`. Storage is temporarily busy or the service is unavailable. |
