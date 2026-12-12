# Ticket Desk operations

## Runtime and build

Use Node.js 26.15.0. The service uses Node built in HTTP, crypto, and SQLite APIs. It has no runtime package dependencies.

```powershell
node --version
npm ci
npm run build
npm start
```

The build writes the compiled ESM service to `dist/` and copies the versioned SQL migrations to `dist/migrations/`. `npm start` launches `dist/main.js`.

Set the required process environment before starting the service. Keep `DATABASE_PATH` on a private persistent local volume. It must be an absolute path. The listener binds only to `127.0.0.1`. `PORT` is optional and defaults to `3000`.

```powershell
$env:DATABASE_PATH = 'D:\TicketDesk\data\tickets.sqlite'
$env:AGENT_EMAIL = 'agent@example.invalid'
$env:AGENT_PASSWORD = '<secret from the host secret store>'
$env:PORT = '3000'
$dataDirectory = Split-Path -Parent $env:DATABASE_PATH
New-Item -ItemType Directory -Path $dataDirectory -Force | Out-Null
npm start
```

Do not put secrets in scripts, command history, service arguments, logs, or support tickets. Provide the agent password through the host secret store and process environment. Agent identity and assignments survive restarts. Keep the configured agent email stable. Changing `AGENT_PASSWORD` and restarting rotates the stored password and revokes that agent's sessions in one transaction. An unchanged password preserves sessions. A customer using the configured agent email or a different configured agent identity prevents startup.

## Network and proxy

The service accepts local loopback traffic only. In production, expose it only through a reverse proxy on the same host. The proxy terminates TLS, redirects HTTP to HTTPS, adds HSTS, limits connections and request rates at the edge, and overwrites `X-Forwarded-For` with the source address of the connected client. Do not append to a client supplied forwarding header. The application trusts one valid address from that header only when the socket peer is loopback. Do not allow other hosts or containers to reach the application port.

Use TLS 1.2 or newer at the proxy, a valid service certificate, and HSTS on the public HTTPS response. Keep the health paths private to local monitoring. Do not publish `/health/live` or `/health/ready` to the public network. The application sends `Cache-Control: no-store`, caps JSON bodies at 32 KiB, accepts only UTF-8 JSON with identity encoding, and applies finite header, request, keep-alive, and socket deadlines. Authentication uses bearer tokens in the `Authorization` header. The proxy and application logs must not record authorization headers, tokens, email addresses, passwords, request bodies, or raw URLs.

Signup and sign in share persistent limits of 30 attempts per IP and 10 per normalized email in each fixed 15 minute UTC window. The proxy must also enforce an edge request limit. A temporary storage failure returns `503`; `429` includes `Retry-After`.

## Health and startup

`GET /health/live` returns `200` while the process can serve HTTP. `GET /health/ready` returns `200` only after configuration, migrations, agent provisioning, maintenance startup, and listener startup succeed, and while the migration history table can be read. It returns `503` during shutdown or when that SQLite probe fails. Health responses contain only a status value. Monitoring should remove an unready process from service and alert on persistent readiness failure.

Startup errors emit a `startup_failed` structured log with a safe `reason` value. The process exits with status 1. Reasons are `invalid_configuration` for missing or invalid environment values, `database_open_failed` when SQLite cannot be opened or configured, `migration_failed` for unreadable migrations or an unsupported database schema, `agent_bootstrap_conflict` when stored identity conflicts with configuration, `agent_bootstrap_failed` for another provisioning failure, and `listen_failed` when the listener cannot bind. `startup_failed` is the fallback reason. Logs omit raw OS and database details and credential values. Correct the named condition, then start the service again.

On SIGINT or SIGTERM, the service stops maintenance, stops accepting requests, drains active connections for up to 15 seconds, closes remaining connections, and closes SQLite. Do not copy a live database file.

## API workflow

These PowerShell examples use placeholders for credentials and IDs. Use HTTPS through the private proxy in production. For local operation, set `$base` to the loopback address and configured port. The reserved test address below is only for direct local examples. In production, the proxy overwrites this header with the real client address.

```powershell
$base = 'http://127.0.0.1:3000'
$customerEmail = 'customer@example.invalid'
$customerPassword = '<customer password of at least 15 characters>'
$agentEmail = $env:AGENT_EMAIL
$agentPassword = $env:AGENT_PASSWORD
$clientAddress = @{ 'X-Forwarded-For' = '198.51.100.20' }

Invoke-RestMethod -Method Post -Uri "$base/v1/accounts" -Headers $clientAddress -ContentType 'application/json' -Body (@{ email = $customerEmail; password = $customerPassword } | ConvertTo-Json -Compress)
$customerSession = Invoke-RestMethod -Method Post -Uri "$base/v1/sessions" -Headers $clientAddress -ContentType 'application/json' -Body (@{ email = $customerEmail; password = $customerPassword } | ConvertTo-Json -Compress)
$customerHeaders = @{ Authorization = "Bearer $($customerSession.accessToken)" }

$ticket = Invoke-RestMethod -Method Post -Uri "$base/v1/tickets" -Headers $customerHeaders -ContentType 'application/json' -Body (@{ title = 'Account access'; description = 'A customer cannot sign in.' } | ConvertTo-Json -Compress)
$ticketId = $ticket.id
Invoke-RestMethod -Method Post -Uri "$base/v1/tickets/$ticketId/comments" -Headers $customerHeaders -ContentType 'application/json' -Body (@{ body = 'The issue began this morning.' } | ConvertTo-Json -Compress)
Invoke-RestMethod -Method Get -Uri "$base/v1/tickets/$ticketId" -Headers $customerHeaders

$agentSession = Invoke-RestMethod -Method Post -Uri "$base/v1/sessions" -Headers $clientAddress -ContentType 'application/json' -Body (@{ email = $agentEmail; password = $agentPassword } | ConvertTo-Json -Compress)
$agentHeaders = @{ Authorization = "Bearer $($agentSession.accessToken)" }
Invoke-RestMethod -Method Post -Uri "$base/v1/tickets/$ticketId/take" -Headers $agentHeaders
Invoke-RestMethod -Method Post -Uri "$base/v1/tickets/$ticketId/comments" -Headers $agentHeaders -ContentType 'application/json' -Body (@{ body = 'I am reviewing the report.' } | ConvertTo-Json -Compress)
Invoke-RestMethod -Method Post -Uri "$base/v1/tickets/$ticketId/resolve" -Headers $agentHeaders
Invoke-RestMethod -Method Delete -Uri "$base/v1/sessions/current" -Headers $customerHeaders
Invoke-RestMethod -Method Delete -Uri "$base/v1/sessions/current" -Headers $agentHeaders
Invoke-RestMethod -Method Get -Uri "$base/health/live"
Invoke-RestMethod -Method Get -Uri "$base/health/ready"
```

Tickets and comments are append only where documented. Reconcile after a lost create or comment response before retrying because retries can create duplicates. Customers see only their tickets. Agents can read all tickets and take open tickets. Only the assigned agent can resolve, and only the owner can reopen a resolved ticket before its seven day deadline.

## Offline backup

Back up daily and before every schema upgrade. Keep seven daily copies in encrypted off host storage with operator managed access. Treat each database and backup as confidential. The database contains customer data, password digests, sessions, and ticket history.

First stop the service with Ctrl+C in its service console or send SIGTERM through the process supervisor. Wait for the process to exit and confirm the listener is closed. Open the stopped database once to checkpoint WAL, require a non busy result, then close that connection before copying. The commands below refuse to copy while a WAL sidecar remains. Run them from the project directory in PowerShell and set `$env:DATABASE_PATH` to the stopped service database.

```powershell
$backup = 'D:\TicketDesk\backups\tickets-2026-12-13.sqlite'
$backupDirectory = Split-Path -Parent $backup
New-Item -ItemType Directory -Path $backupDirectory -Force | Out-Null
$env:VERIFY_PATH = $env:DATABASE_PATH
node --input-type=module -e 'import { DatabaseSync } from "node:sqlite"; const db = new DatabaseSync(process.env.VERIFY_PATH); const result = db.prepare("PRAGMA wal_checkpoint(TRUNCATE)").get(); db.close(); if (result.busy !== 0) process.exitCode = 1; console.log(`checkpoint_busy=${result.busy} checkpointed=${result.checkpointed}`);'
$wal = "$env:DATABASE_PATH-wal"
if (Test-Path -LiteralPath $wal) { throw 'WAL remains. Keep the service stopped and resolve the SQLite sidecar before copying.' }
Copy-Item -LiteralPath $env:DATABASE_PATH -Destination $backup
$env:VERIFY_PATH = $backup
node --input-type=module -e 'import { DatabaseSync } from "node:sqlite"; const db = new DatabaseSync(process.env.VERIFY_PATH, { readOnly: true }); const row = db.prepare("PRAGMA integrity_check").get(); db.close(); if (row.integrity_check !== "ok") process.exitCode = 1; console.log(row.integrity_check);'
```

Require the integrity command to print `ok`. Store the copy in encrypted off host storage, verify that the copy can be read, and record its date and checksum in the operator backup inventory. Do not store the checksum beside a publicly accessible copy.

## Offline restore and upgrade

Keep the service stopped throughout restore. Restore to a new private local path first, preserve the original database until validation is complete, and revoke every restored session before the service can start. Revocation is required because a backup may contain tokens already revoked in the live database. The service stores only token digests, so deleting session rows invalidates every token in the restored copy.

```powershell
$env:RESTORE_PATH = 'D:\TicketDesk\restore\tickets.sqlite'
$restoreDirectory = Split-Path -Parent $env:RESTORE_PATH
New-Item -ItemType Directory -Path $restoreDirectory -Force | Out-Null
Copy-Item -LiteralPath $backup -Destination $env:RESTORE_PATH
node --input-type=module -e 'import { DatabaseSync } from "node:sqlite"; const db = new DatabaseSync(process.env.RESTORE_PATH); const check = db.prepare("PRAGMA integrity_check").get(); if (check.integrity_check !== "ok") { db.close(); throw new Error("integrity check failed"); } db.exec("DELETE FROM sessions; PRAGMA wal_checkpoint(TRUNCATE);"); db.close(); console.log("integrity=ok restored_sessions=revoked");'
$env:DATABASE_PATH = $env:RESTORE_PATH
npm start
```

Confirm readiness is `200`, sign in again to obtain fresh customer and agent sessions, and verify required ticket history before directing traffic to the restored service. Do not restore the former session rows. Keep the original database and backup protected until the restored service and records are confirmed.

Keep the database directory ACL limited to the service identity and authorized operators. Verify the ACL with `icacls` before startup, including after restore. The service identity needs write access to the database directory because SQLite uses WAL sidecar files.

For a schema upgrade, first make and verify an offline backup using the same stop and copy steps. Install the reviewed application build and its matching `dist/migrations/` directory together, then start it against the database. Ordered migrations run before the service listens. A migration failure or a database newer than the service stops startup and emits `migration_failed`. Restore the verified pre upgrade copy offline if recovery is needed, revoke all restored sessions, and start the matching application build. Never copy a database while the service is running or separate the compiled service from its migrations.
