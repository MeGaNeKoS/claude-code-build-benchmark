# Operator guide

Run one Room Booking process on a host with a local disk. Give it a dedicated account with permission to run the binary and read and write the database. Give that account permission to create, write and remove files in the database directory so SQLite can manage its WAL and shared memory files. Restrict that directory and the service environment to the service account and host administrators. The TLS proxy needs network access to the loopback listener only.

## Build on Windows

Run these commands in PowerShell from the repository root. Start with Go 1.22.5 or newer. Set `GOTOOLCHAIN` to select Go 1.26.11 and let Go download it if needed.

```powershell
$env:GOTOOLCHAIN = 'go1.26.11'
go version
New-Item -ItemType Directory -Path bin -Force | Out-Null
go build -o .\bin\room-booking.exe .\cmd\room-booking
```

To install and run the repository linter, use the pinned version with the same Go toolchain. Set `GOTOOLCHAIN` explicitly for the versioned install. Save and restore `GOBIN` so the install stays in this repository.

```powershell
$priorGoBin = $env:GOBIN
$env:GOTOOLCHAIN = 'go1.26.11'
try {
    $env:GOBIN = (Resolve-Path bin).Path
    go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.10.1
} finally {
    $env:GOBIN = $priorGoBin
}
.\bin\golangci-lint.exe version
.\bin\golangci-lint.exe run
```

## Configure and start

| Variable | Value |
| --- | --- |
| `ROOM_BOOKING_LISTEN` | Optional. A loopback IP and a port from 1 to 65535. The default is `127.0.0.1:8080`. Use brackets around an IPv6 address. |
| `ROOM_BOOKING_DB` | Required. A local SQLite file path. Use an absolute path in a writable directory that already exists. |
| `ROOM_BOOKING_ZONE` | Required. The IANA name for the booking calendar, such as `Asia/Tokyo`. Keep the exact name on restarts. |
| `ROOM_BOOKING_ADMIN_EMAIL` | Required. The admin email. The service trims and lowercases it. Keep the same normalized email on restarts. |
| `ROOM_BOOKING_ADMIN_PASSWORD` | Required. The admin password, from 12 to 128 Unicode code points. Spaces count and are preserved. Supply it through the service environment. |

The TLS proxy listens on HTTPS on the same host and forwards plain HTTP to `ROOM_BOOKING_LISTEN`. Configure a certificate for the public hostname. Pass the path, query, method, body and `Authorization` header through and return the upstream status and headers. Disable response buffering for `/v1/exports/bookings.csv` so clients can receive the CSV as it streams. Keep `/healthz` and `/readyz` on the loopback listener for local probes. Omit bearer tokens, request bodies and query strings from proxy logs.

For a disposable run, use a free local port and a fresh directory. The sample passwords are for this run only.

```powershell
$demo = New-Item -ItemType Directory -Path (Join-Path ([IO.Path]::GetTempPath()) "room-booking-$([guid]::NewGuid())")
$env:ROOM_BOOKING_LISTEN = '127.0.0.1:18080'
$env:ROOM_BOOKING_DB = Join-Path $demo.FullName 'rooms.sqlite'
$env:ROOM_BOOKING_ZONE = 'UTC'
$env:ROOM_BOOKING_ADMIN_EMAIL = 'admin@example.test'
$env:ROOM_BOOKING_ADMIN_PASSWORD = 'DemoAdmin First 2026'
.\bin\room-booking.exe
```

Startup creates or opens the database, applies embedded migrations, checks the pinned time zone and provisions the admin before opening the listener. Startup fails if the zone or admin email differs from the stored value or a member already has the configured admin email. Start the process under the service account with its configured environment and capture standard error.

## Probe and read logs

From another PowerShell prompt on the host, run the probes and the [HTTP examples](HTTP.md#disposable-run).

```powershell
curl.exe -i http://127.0.0.1:18080/healthz
curl.exe -i http://127.0.0.1:18080/readyz
```

Liveness returns `200` with `{"status":"live"}` when the process answers. Readiness returns `200` with `{"status":"ready"}` when it accepts traffic and the database responds. Wait for readiness before sending traffic. A readiness failure returns `503` while the endpoint can still answer.

The process writes JSON logs to standard error. Request logs record the request ID, method, route pattern, status and duration in nanoseconds. Look up an `X-Request-ID` in those logs. Request records omit raw queries, headers, bodies and personal identifiers.

## Stop, restart and rotate the admin password

Press Ctrl+C in the server console. A supervisor on a host that supports `SIGTERM` can send that signal. Wait for exit before restarting. Shutdown clears readiness, closes the listener and gives active requests up to five seconds to finish before cancelling them and closing the database. Look for `room booking stopping` in the log.

To restart, run `.\bin\room-booking.exe` again with the same database, zone, admin email and password. Probe readiness and read the member's bookings again to confirm the database reopened.

To rotate, stop the service, change `ROOM_BOOKING_ADMIN_PASSWORD` in its environment and start with the same database, zone and email. For the disposable run, set `$env:ROOM_BOOKING_ADMIN_PASSWORD = 'DemoAdmin Second 2026'`. Startup updates the password and revokes all admin sessions together. The old admin token and password should each return `401`. Sign in with the new password and repeat the admin export. After the final stop, remove the disposable directory to discard the database and any side files.
