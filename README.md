# Ticket Desk

Ticket Desk is a private HTTP service backed by SQLite. It requires Python 3.11.9.

## Configuration and launch

Create the virtual environment and install the pinned dependencies:

```powershell
py -3.11 -m venv .venv
.venv\Scripts\python.exe -m pip install -r requirements.txt
```

Set `TICKET_DESK_AGENT_EMAIL` and `TICKET_DESK_AGENT_PASSWORD` before startup. The service refuses startup if provisioning settings are invalid. Optional settings are `TICKET_DESK_HOST` (default `127.0.0.1`), `TICKET_DESK_PORT` (default `8000`), `TICKET_DESK_DB_PATH` (default `ticket-desk.sqlite3` in the working directory), and `TICKET_DESK_TRUSTED_PROXY_IP` (one exact proxy peer IP).

Launch with:

```powershell
.venv\Scripts\python.exe -m ticket_desk
```

The service binds only to the configured private listener. Keep it behind a TLS terminating ingress. Configure the ingress to cap request bodies at 32 KiB, enforce a 10 second body receive deadline, limit connections, and stop accepting requests before sending shutdown. Set `TICKET_DESK_TRUSTED_PROXY_IP` only when a fixed ingress peer is used. Forwarded client addresses are accepted only from that exact peer. Direct requests use the socket peer address. The application admits 32 in flight requests, and Uvicorn caps connections at 64. The process drains for up to 10 seconds; configure the supervisor shutdown grace period to at least 15 seconds.

## Operations

Run the process under a service supervisor that restarts a nonzero exit and sends a graceful interrupt on shutdown. Startup applies migrations and provisions the configured agent before serving. Agent email is fixed after provisioning. Set a new agent password to rotate credentials and revoke existing agent sessions, then restart the process. Keep the environment file readable only by the service account.

Logs are newline separated JSON on standard output. `http_request` records request ID, route template, status, and duration. Refusals use `request_rejected` with a reason code. Logs do not include request bodies, raw URLs, emails, passwords, tokens, or SQL details. Send logs to the host's protected log service.

Use SQLite's online backup API while the service is running. For example, run this PowerShell command from the service directory, replacing the paths:

```powershell
.venv\Scripts\python.exe -c "import sqlite3; source=sqlite3.connect('ticket-desk.sqlite3'); target=sqlite3.connect('ticket-desk-backup.sqlite3'); source.backup(target); target.close(); source.close()"
```

Restore to a new path, then check the database before starting a separate service instance:

```powershell
.venv\Scripts\python.exe -c "import sqlite3; db=sqlite3.connect('ticket-desk-restored.sqlite3'); print(db.execute('PRAGMA integrity_check').fetchone()[0]); db.close()"
$env:TICKET_DESK_DB_PATH = (Resolve-Path .\ticket-desk-restored.sqlite3).Path
.venv\Scripts\python.exe -m ticket_desk
```

The integrity result must be `ok`. Do not point two service instances at the same SQLite path. The service uses SQLite's online backup API through Python's `Connection.backup` method.

## HTTP contract

The API reference is in [API.md](API.md). The generated OpenAPI document is [openapi.json](openapi.json). Neither is served by the public application. Liveness is `GET /health/live`; readiness is `GET /health/ready`.
