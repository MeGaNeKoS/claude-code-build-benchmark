# Ticket Desk

Ticket Desk is a single Rust service with a local SQLite database. It listens on `127.0.0.1:8080` by default and expects a private reverse proxy in front of it. Keep the database on local persistent storage and run one service instance for each database file.

## Build and configure on Windows

Install Rust 1.94, PowerShell 7, and `sqlite3.exe`. From the repository root, build the locked package:

```powershell
cargo build --locked
```

Set `TICKET_DESK_DB_PATH` to a persistent SQLite file. `TICKET_DESK_BIND` is optional and defaults to `127.0.0.1:8080`. Set `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD_FILE` for the one configured agent. The password file must contain the exact UTF-8 password, without a byte order mark or a trailing newline. Passwords must contain 15 to 128 Unicode characters.

The following creates a UTF-8 password file without printing the password or adding a newline:

```powershell
$agentPasswordFile = Join-Path $PWD 'secrets\agent-password.txt'
New-Item -ItemType Directory -Force (Split-Path $agentPasswordFile) | Out-Null
$securePassword = Read-Host 'Agent password' -AsSecureString
$passwordPointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($securePassword)
try {
    $agentPassword = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($passwordPointer)
    [IO.File]::WriteAllText($agentPasswordFile, $agentPassword, [Text.UTF8Encoding]::new($false))
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($passwordPointer)
    $agentPassword = $null
}
```

Set the service environment and run the built binary in the foreground. Press Ctrl+C in that console for graceful shutdown.

```powershell
$env:TICKET_DESK_DB_PATH = Join-Path $PWD 'data\ticket-desk.sqlite'
$env:TICKET_DESK_AGENT_EMAIL = 'support@example.test'
$env:TICKET_DESK_AGENT_PASSWORD_FILE = $agentPasswordFile
$env:TICKET_DESK_BIND = '127.0.0.1:8080'
New-Item -ItemType Directory -Force (Split-Path $env:TICKET_DESK_DB_PATH) | Out-Null
try {
    .\target\debug\ticket-desk.exe
} finally {
    Remove-Item Env:TICKET_DESK_DB_PATH, Env:TICKET_DESK_AGENT_EMAIL, Env:TICKET_DESK_AGENT_PASSWORD_FILE, Env:TICKET_DESK_BIND -ErrorAction SilentlyContinue
}
```

The first startup creates the agent. Later starts with the same email and password preserve the agent ID and sessions. A password change rotates the stored password and revokes the agent sessions. A changed agent email or an email already used by a customer prevents startup.

## Local proxy requirements

The service is intended for one process, a local persistent database file, and a private proxy connection. Do not expose the service listener directly to the public network. The proxy operator terminates TLS, sets HSTS for HTTPS responses, blocks public access to health routes, and keeps the link to the service private.

The proxy operator also limits slow headers and bodies, connections, and source IP request rates. Use five seconds for headers, ten seconds for bodies, 60 requests per minute per IP across signup and sign in, and 300 requests per minute per IP overall as starting limits. Do not retry write requests automatically. The service enforces a 64 KiB request body limit and a ten second request deadline. It binds to loopback by default. See [storage and operation](ARCHITECTURE.md#storage-and-operation).

## API use

Routes are relative to `/api/v1`. JSON objects reject unknown fields. Protected requests use `Authorization: Bearer <token>`. Keep tokens in memory and send them only over the private TLS proxy. The following PowerShell examples use the local service directly for development.

Create a customer account and sign in without placing the password or bearer token in command history or output:

```powershell
$customerEmail = 'customer@example.test'
$securePassword = Read-Host 'Customer password' -AsSecureString
$passwordPointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($securePassword)
try {
    $customerPassword = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($passwordPointer)
    $credentials = @{ email = $customerEmail; password = $customerPassword } | ConvertTo-Json -Compress
    Invoke-WebRequest -Method Post -Uri 'http://127.0.0.1:8080/api/v1/accounts' -ContentType 'application/json' -Body $credentials | Out-Null
    $customerSession = Invoke-RestMethod -Method Post -Uri 'http://127.0.0.1:8080/api/v1/sessions' -ContentType 'application/json' -Body $credentials
} finally {
    [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($passwordPointer)
    $customerPassword = $null
    $credentials = $null
}
$customerHeaders = @{ Authorization = "Bearer $($customerSession.token)" }
```

Create a ticket, list tickets, and add a comment. Each ticket creation and comment request needs its own UUIDv4 `Idempotency-Key`.

```powershell
$ticketBody = @{ title = 'Login issue'; description = 'The login page returns an error.' } | ConvertTo-Json -Compress
$ticketHeaders = $customerHeaders.Clone()
$ticketHeaders['Idempotency-Key'] = [guid]::NewGuid().ToString()
$ticket = Invoke-RestMethod -Method Post -Uri 'http://127.0.0.1:8080/api/v1/tickets' -Headers $ticketHeaders -ContentType 'application/json' -Body $ticketBody
$ticketPage = Invoke-RestMethod -Uri 'http://127.0.0.1:8080/api/v1/tickets?limit=25' -Headers $customerHeaders
$commentHeaders = $customerHeaders.Clone()
$commentHeaders['Idempotency-Key'] = [guid]::NewGuid().ToString()
$commentBody = @{ body = 'I can reproduce this.' } | ConvertTo-Json -Compress
$comment = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/api/v1/tickets/$($ticket.id)/comments" -Headers $commentHeaders -ContentType 'application/json' -Body $commentBody
```

Sign in as the configured agent, take and resolve the ticket, then reopen it as its customer owner. State action endpoints accept no body.

```powershell
$agentPassword = [IO.File]::ReadAllText($env:TICKET_DESK_AGENT_PASSWORD_FILE)
$agentCredentials = @{ email = $env:TICKET_DESK_AGENT_EMAIL; password = $agentPassword } | ConvertTo-Json -Compress
$agentSession = Invoke-RestMethod -Method Post -Uri 'http://127.0.0.1:8080/api/v1/sessions' -ContentType 'application/json' -Body $agentCredentials
$agentPassword = $null
$agentCredentials = $null
$agentHeaders = @{ Authorization = "Bearer $($agentSession.token)" }
$take = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/api/v1/tickets/$($ticket.id)/take" -Headers $agentHeaders
$resolved = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/api/v1/tickets/$($ticket.id)/resolve" -Headers $agentHeaders
$reopened = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8080/api/v1/tickets/$($ticket.id)/reopen" -Headers $customerHeaders
```

Pages default to 25 items and accept limits from 1 to 100. Pass the returned `next_cursor` as the next page's `cursor`. Tickets list newest first; comments list oldest first. Private responses include `Cache-Control: no-store`. All timestamps are UTC RFC 3339. Ticket creation and comment replay with the same normalized body returns the existing resource; changed data with the same key returns `409`.

The complete route table, role and state rules, status codes, Problem Details fields, and closure deadline are in the [HTTP contract](ARCHITECTURE.md#http-contract) and [tickets and comments](ARCHITECTURE.md#tickets-and-comments) sections. The health routes are `/health/live` and `/health/ready`.

## SQLite backup and restore

Use the installed `sqlite3.exe`. The online `.backup` command is safe while the service is running and includes committed WAL data. Keep the backup in a protected location.

```powershell
$sqlite = (Get-Command sqlite3.exe -ErrorAction Stop).Source
$databaseFile = [IO.Path]::GetFullPath($env:TICKET_DESK_DB_PATH)
$backupFile = [IO.Path]::GetFullPath((Join-Path $PWD 'backups\ticket-desk-backup.sqlite'))
New-Item -ItemType Directory -Force (Split-Path $backupFile) | Out-Null
& $sqlite $databaseFile ".backup '$backupFile'"
if ($LASTEXITCODE -ne 0) { throw 'SQLite backup failed' }
```

Restore into a new file, never over the file used by a running service. Verify the restored database before switching the configured path.

```powershell
$restoredFile = [IO.Path]::GetFullPath((Join-Path $PWD 'restore-check\ticket-desk.sqlite'))
New-Item -ItemType Directory -Force (Split-Path $restoredFile) | Out-Null
& $sqlite $restoredFile ".restore '$backupFile'"
if ($LASTEXITCODE -ne 0) { throw 'SQLite restore failed' }
$integrity = & $sqlite $restoredFile 'PRAGMA integrity_check;'
if ($integrity -ne 'ok') { throw 'Restored database failed integrity_check' }
& $sqlite $restoredFile 'SELECT count(*) AS accounts FROM accounts; SELECT count(*) AS tickets FROM tickets; SELECT count(*) AS comments FROM comments;'
```

Start the service with `TICKET_DESK_DB_PATH` set to the restored file and the same agent credentials. Sign in as the agent and as a customer to verify credentials, then read a restored ticket before directing the proxy to the restored service. The database contains only password hashes and session token digests.
