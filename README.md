# Room booking

One Go process serves a shared seat reservation API backed by a local SQLite file. A booking reserves one seat for one hour. See [Architecture](ARCHITECTURE.md) for the module map, storage rules and calendar policy.

## Build on this machine

Use PowerShell 7 in the repository root. The installed Go 1.22.5 launcher downloads Go 1.26.11. The module pins that toolchain, modernc.org/sqlite v1.64.0 and Goose v3.30.2.

```powershell
$env:GOTOOLCHAIN = 'go1.26.11'
go version
go mod download
New-Item -ItemType Directory -Force bin | Out-Null
go build -o .\bin\room-booking.exe .
```

Build golangci-lint v2.16.0 into the ignored repository directory. The temporary installation path leaves the shared binary in `~/go/bin` alone.

```powershell
$previousBin = $env:GOBIN
try {
    $env:GOBIN = (Resolve-Path .\bin).Path
    go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
} finally {
    $env:GOBIN = $previousBin
}
.\bin\golangci-lint.exe version
.\bin\golangci-lint.exe run --max-same-issues=0 --max-issues-per-linter=0 ./...
```

## Start the server

| Environment variable | Setting |
| --- | --- |
| TIME_ZONE | Required IANA name such as UTC or Asia/Tokyo. Stored on first use. |
| ADMIN_EMAIL | Required, fixed after the first startup. |
| ADMIN_PASSWORD | Required, 12 to 128 Unicode characters. Changing it rotates the password at startup and revokes all admin sessions. |
| DB_PATH | Local SQLite path. Defaults to `data/booking.sqlite` relative to the working directory. |
| LISTEN_ADDR | TCP address. Defaults to `127.0.0.1:8080`. |

Use a private working directory for a local run. Enter a disposable admin address and password when prompted. The examples below use UTC.

```powershell
$env:TIME_ZONE = 'UTC'
$env:ADMIN_EMAIL = Read-Host 'Admin email'
$env:ADMIN_PASSWORD = Read-Host 'Admin password' -MaskInput
try {
    .\bin\room-booking.exe
} finally {
    Remove-Item Env:ADMIN_PASSWORD
}
```

On the server, use a dedicated service account, a fixed working directory and an absolute database path. Restrict access to the data directory and SQLite file, including the WAL and SHM files, to that account. On Windows set directory ACLs explicitly. On Unix use directory mode 0700. Give the service manager the environment and protect its secrets. Keep credentials out of Git, shell history and proxy logs.

Run one instance per file. The reverse proxy terminates TLS and forwards HTTP to the private listener. Forward Authorization unchanged, preserve encoded query values, disable caching of private responses and allow streamed downloads. The service uses a 64 KiB body limit, a 15 second read timeout and a 60 second write timeout. Drain structured request logs from stderr continuously.

Startup applies embedded Goose migrations in order, checks the stored zone, provisions the sole administrator and prunes expired records before listening. Configuration and bootstrap failures exit nonzero. Resolve the logged error and restart with the same file. A changed zone or admin address requires restoring the original setting. For a disposable installation, stop the service and run `.\bin\room-booking.exe rollback` with the same environment to reverse one migration. This drops the affected tables and their contents. Normal startup reapplies missing migrations.

Use `GET /health` for liveness and `GET /ready` for storage readiness. Both are public. Stop with Ctrl+C or SIGTERM. The service marks itself unready, drains requests for up to 30 seconds, cancels remaining work and closes SQLite. Allow the service manager more than 30 seconds before forcing termination.

## Book a seat

Open a second PowerShell 7 session. Use a fresh local database and enter the same admin credentials as above. Choose a new email for the member. Public signup accepts an ASCII email address and a password of 12 to 128 Unicode characters.

```powershell
$api = 'http://127.0.0.1:8080/v1'
$adminLogin = @{
    email = Read-Host 'Admin email'
    password = Read-Host 'Admin password' -MaskInput
} | ConvertTo-Json
$memberLogin = @{
    email = Read-Host 'Member email'
    password = Read-Host 'Member password' -MaskInput
} | ConvertTo-Json
$json = @{ Method = 'Post'; ContentType = 'application/json' }
Invoke-RestMethod "$api/accounts" @json -Body $memberLogin
$adminSession = Invoke-RestMethod "$api/sessions" @json -Body $adminLogin
$memberSession = Invoke-RestMethod "$api/sessions" @json -Body $memberLogin
$admin = @{ Authorization = "Bearer $($adminSession.token)" }
$member = @{ Authorization = "Bearer $($memberSession.token)" }
Remove-Variable adminLogin, memberLogin, adminSession, memberSession
```

Each login returns a random bearer token once. Only its digest is stored. Tokens expire in 24 hours. Five failed attempts for one canonical email in a rolling 15 minutes block further attempts until the oldest failure expires. Success leaves recent failures counted.

Create a room open daily from 09:00 until 17:00. Weekdays run from Monday (1) to Sunday (7). Omitted weekdays are closed. Spans may be disjoint and end at 24.

```powershell
$roomBody = @{
    name = 'Studio'
    capacity = 1
    opening_hours = @(1..7 | ForEach-Object { @{ weekday = $_; start = 9; end = 17 } })
} | ConvertTo-Json -Depth 4
$room = Invoke-RestMethod "$api/rooms" @json -Headers $admin -Body $roomBody
$date = [DateTime]::UtcNow.AddDays(1).ToString('yyyy-MM-dd')
$schedule = "$api/rooms/$($room.id)/schedule?date=$date"
$day = (Invoke-WebRequest $schedule -Headers $member).Content
$start = [System.Text.Json.JsonDocument]::Parse([string]$day).RootElement[0].GetProperty('start').GetString()
$slot = @{ room_id = $room.id; start = $start } | ConvertTo-Json
$booking = Invoke-RestMethod "$api/bookings" @json -Headers $admin -Body $slot
Invoke-RestMethod "$api/waitlist" @json -Headers $member -Body $slot
Invoke-RestMethod "$api/bookings/$($booking.id)" -Method Delete -Headers $admin
Invoke-RestMethod "$api/bookings" -Headers $member
Invoke-RestMethod $schedule -Headers $admin
```

The member now holds the seat. Each slot lasts exactly one elapsed hour. Use a start string from the schedule with its original offset. Repeated hours have distinct offsets and skipped hours have no start. The booking window ends after the 30th local day ahead. One person can hold one booking per instant across all rooms.

A wait requires a full slot and no personal booking at that hour. People see their own active entries without positions. Cancellation, moves and capacity increases promote eligible waiters in order. Promotion drops anyone already booked at that hour and continues. Entries expire at the start. Read personal bookings to see promotions.

## Routes

All paths below use `/v1`. Send JSON objects with the documented fields. All routes except signup and sign in require a bearer token.

| Request | Result |
| --- | --- |
| POST /accounts | Create a member with email and password. |
| POST /sessions | Exchange email and password for a token. |
| DELETE /sessions/current | Revoke the presented token. |
| GET /rooms, GET /rooms/{id} | Browse active rooms and hours. |
| GET /rooms/availability?start= | Find rooms with a free seat. Encode a positive offset's plus as %2B. |
| GET /rooms/{id}/schedule?date= | Return all open slots with start, end, capacity and taken. Only admins see emails. |
| POST /rooms, PATCH /rooms/{id}, DELETE /rooms/{id} | Admin only. Create, edit supplied fields or retire. Supplied opening_hours replaces the entire week. |
| POST /bookings | Confirm one seat with room_id and start. |
| GET /bookings, GET /bookings/{id} | Read personal records, including cancellations. |
| PATCH /bookings/{id} | Move to room_id and start. A refused move retains the original. |
| DELETE /bookings/{id} | Cancel and retain the record. |
| POST /waitlist, GET /waitlist, DELETE /waitlist/{id} | Join with room_id and start, list active waits or withdraw. |
| GET /admin/bookings.csv | Export an inclusive local date range. |

Personal lists accept `?after=0&limit=50`. Use the last returned ID as the next cursor. The maximum limit is 200. Only owners can move or cancel before the start, including when the caller is an admin. Room changes that would strand future bookings return the first affected hour and occupancy.

## Export and sign out

Use `from` and `to` in YYYY-MM-DD format, up to 366 dates inclusive. Omit `room_id` for all rooms including retired rooms. The filter uses the local slot date. Output includes cancellations, excludes waits and uses the current room name. Formula prefixes in untrusted text receive a leading tab inside a quoted cell. Preserve that tab when opening the file in a spreadsheet. Treat exports as private.

```powershell
$uri = "$api/admin/bookings.csv?from=$date&to=$date&room_id=$($room.id)"
$destination = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName() + '.csv')
Invoke-WebRequest $uri -Headers $admin -OutFile $destination
Get-Content -LiteralPath $destination
Remove-Item -LiteralPath $destination
Invoke-RestMethod "$api/sessions/current" -Method Delete -Headers $member
Invoke-RestMethod "$api/sessions/current" -Method Delete -Headers $admin
Remove-Variable member, admin
```

## Refusals and recovery

Errors use `application/problem+json`. Read `detail` for the reason, `code` for program logic and `errors` for field issues. Match `request_id` or the X-Request-ID response header to the JSON log line.

| HTTP status | Examples |
| --- | --- |
| 400 | `invalid_email`, `invalid_password`, `invalid_hours`, `invalid_offset`, `off_grid`, `outside_window`, `invalid_range` |
| 401, 403 | `invalid_session`, `invalid_credentials`, `permission_required` |
| 404, 405 | `not_found` for absent or private records, `method_not_allowed` |
| 409 | `room_full`, `personal_conflict`, `room_closed`, `slot_started`, `duplicate_wait`, `seats_available`, `stranded_bookings`, `already_cancelled` |
| 413 | `request_too_large` |
| 429 | `sign_in_blocked`. Wait the Retry-After seconds. |
| 500, 503 | `internal_error`, `storage_unavailable` |

A busy SQLite lock has a five second timeout. If a write disconnects or times out, read the affected room, personal bookings or waits before repeating it. A committed operation can survive a lost response. For an interrupted export discard the partial file and request a fresh snapshot. A streaming response can log 200 before a disconnect. Look for an aborted request with the same request ID.
